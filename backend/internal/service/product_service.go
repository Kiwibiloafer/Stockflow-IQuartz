package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/domain"
	"stockflow/backend/internal/repository"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

type ProductService struct {
	pool      *pgxpool.Pool
	products  *repository.ProductRepository
	movements *repository.MovementRepository
}

func NewProductService(
	pool *pgxpool.Pool,
	products *repository.ProductRepository,
	movements *repository.MovementRepository,
) *ProductService {
	return &ProductService{
		pool:      pool,
		products:  products,
		movements: movements,
	}
}

func (s *ProductService) List(ctx context.Context, filter domain.ProductListFilter) (domain.ProductListResult, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	filter.Status = strings.ToLower(strings.TrimSpace(filter.Status))

	switch filter.Status {
	case "", "all", "active", "inactive", "low_stock":
	default:
		return domain.ProductListResult{}, domain.NewBadRequest(
			domain.CodeValidationError,
			"Invalid status filter; must be one of: all, active, inactive, low_stock",
		)
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := s.products.List(ctx, s.pool, filter)
	if err != nil {
		return domain.ProductListResult{}, err
	}

	return domain.ProductListResult{
		Data:  items,
		Page:  filter.Page,
		Limit: filter.Limit,
		Total: total,
	}, nil
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := s.products.GetByID(ctx, s.pool, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Product{}, domain.NewNotFound(fmt.Sprintf("Product #%d not found", id))
		}
		return domain.Product{}, err
	}
	return p, nil
}

func (s *ProductService) Create(ctx context.Context, input domain.CreateProductInput) (domain.Product, error) {
	input.SKU = strings.TrimSpace(input.SKU)
	input.Name = strings.TrimSpace(input.Name)

	if input.SKU == "" {
		return domain.Product{}, domain.NewBadRequest(domain.CodeValidationError, "SKU is required")
	}
	if input.Name == "" {
		return domain.Product{}, domain.NewBadRequest(domain.CodeValidationError, "Product name is required")
	}
	if input.Price < 0 {
		return domain.Product{}, domain.NewBadRequest(domain.CodeValidationError, "Price must be a non-negative integer")
	}

	created, err := s.products.Create(ctx, s.pool, input)
	if err != nil {
		if repository.IsPgCode(err, pgUniqueViolation) {
			return domain.Product{}, domain.NewConflict(
				domain.CodeDuplicateSKU,
				fmt.Sprintf("A product with SKU %s already exists", input.SKU),
			)
		}
		return domain.Product{}, err
	}

	return created, nil
}

func (s *ProductService) Update(ctx context.Context, id int64, input domain.UpdateProductInput) (domain.Product, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Product{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	existing, err := s.products.GetByIDForUpdate(ctx, tx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Product{}, domain.NewNotFound(fmt.Sprintf("Product #%d not found", id))
		}
		return domain.Product{}, err
	}

	if input.SKU != nil && strings.TrimSpace(*input.SKU) != existing.SKU {
		return domain.Product{}, domain.NewBadRequest(
			domain.CodeSKUImmutable,
			"SKU cannot be changed after a product is created",
		)
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Product{}, domain.NewBadRequest(domain.CodeValidationError, "Product name is required")
	}
	if input.Price == nil || *input.Price < 0 {
		return domain.Product{}, domain.NewBadRequest(domain.CodeValidationError, "Price is required and must be a non-negative integer")
	}

	isActive := existing.IsActive
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	updated, err := s.products.Update(ctx, tx, id, name, *input.Price, isActive)
	if err != nil {
		return domain.Product{}, err
	}

	lastMovementAt, err := s.movements.GetLastMovementAt(ctx, tx, id)
	if err != nil {
		return domain.Product{}, err
	}
	updated.LastMovementAt = lastMovementAt

	if err := tx.Commit(ctx); err != nil {
		return domain.Product{}, fmt.Errorf("commit tx: %w", err)
	}

	return updated, nil
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	existing, err := s.products.GetByIDForUpdate(ctx, tx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NewNotFound(fmt.Sprintf("Product #%d not found", id))
		}
		return err
	}

	hasHistory, err := s.products.HasHistory(ctx, tx, existing.ID, existing.SKU)
	if err != nil {
		return err
	}
	if hasHistory {
		return domain.NewConflict(
			domain.CodeProductHasHistory,
			fmt.Sprintf("Product %s cannot be deleted because it has stock movement or sales order history", existing.SKU),
		)
	}

	deleted, err := s.products.Delete(ctx, tx, id)
	if err != nil {
		if repository.IsPgCode(err, pgForeignKeyViolation) {
			return domain.NewConflict(
				domain.CodeProductHasHistory,
				fmt.Sprintf("Product %s cannot be deleted because it has stock movement or sales order history", existing.SKU),
			)
		}
		return err
	}
	if !deleted {
		return domain.NewNotFound(fmt.Sprintf("Product #%d not found", id))
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (s *ProductService) AdjustStock(ctx context.Context, id int64, input domain.AdjustStockInput) (domain.AdjustStockResult, error) {
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))
	input.Note = strings.TrimSpace(input.Note)

	if input.Type != domain.MovementTypeIn && input.Type != domain.MovementTypeOut {
		return domain.AdjustStockResult{}, domain.NewBadRequest(
			domain.CodeValidationError,
			"Adjustment type must be 'in' or 'out'",
		)
	}
	if input.Qty <= 0 {
		return domain.AdjustStockResult{}, domain.NewBadRequest(
			domain.CodeValidationError,
			"Quantity must be a positive integer",
		)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.AdjustStockResult{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	existing, err := s.products.GetByIDForUpdate(ctx, tx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AdjustStockResult{}, domain.NewNotFound(fmt.Sprintf("Product #%d not found", id))
		}
		return domain.AdjustStockResult{}, err
	}

	var updated domain.Product
	if input.Type == domain.MovementTypeOut {
		if existing.Stock < input.Qty {
			return domain.AdjustStockResult{}, domain.NewInsufficientStock(existing.SKU, input.Qty, existing.Stock)
		}
		updated, err = s.products.DeductStockGuarded(ctx, tx, id, input.Qty)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.AdjustStockResult{}, domain.NewInsufficientStock(existing.SKU, input.Qty, existing.Stock)
			}
			return domain.AdjustStockResult{}, err
		}
	} else {
		if existing.Stock > math.MaxInt32-input.Qty {
			return domain.AdjustStockResult{}, domain.NewBadRequest(
				domain.CodeValidationError,
				"Adjusted stock exceeds maximum supported quantity",
			)
		}
		updated, err = s.products.AddStock(ctx, tx, id, input.Qty)
		if err != nil {
			return domain.AdjustStockResult{}, err
		}
	}

	movement, err := s.movements.Create(ctx, tx, id, input.Type, input.Qty, input.Note)
	if err != nil {
		return domain.AdjustStockResult{}, err
	}

	movementTime := movement.CreatedAt
	updated.LastMovementAt = &movementTime

	if err := tx.Commit(ctx); err != nil {
		return domain.AdjustStockResult{}, fmt.Errorf("commit tx: %w", err)
	}

	return domain.AdjustStockResult{
		Product:  updated,
		Movement: movement,
	}, nil
}

func (s *ProductService) ListMovements(ctx context.Context, productID int64) ([]domain.StockMovement, error) {
	if _, err := s.products.GetByID(ctx, s.pool, productID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFound(fmt.Sprintf("Product #%d not found", productID))
		}
		return nil, err
	}

	return s.movements.ListByProductID(ctx, s.pool, productID)
}
