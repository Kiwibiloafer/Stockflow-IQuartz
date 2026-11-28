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

type OrderService struct {
	pool      *pgxpool.Pool
	products  *repository.ProductRepository
	movements *repository.MovementRepository
	orders    *repository.OrderRepository
}

func NewOrderService(
	pool *pgxpool.Pool,
	products *repository.ProductRepository,
	movements *repository.MovementRepository,
	orders *repository.OrderRepository,
) *OrderService {
	return &OrderService{
		pool:      pool,
		products:  products,
		movements: movements,
		orders:    orders,
	}
}

func safeMulInt64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > math.MaxInt64/b {
		return 0, false
	}
	return a * b, true
}

func safeAddInt64(a, b int64) (int64, bool) {
	if b > math.MaxInt64-a {
		return 0, false
	}
	return a + b, true
}

func (s *OrderService) Create(ctx context.Context, input domain.CreateOrderInput) (domain.Order, error) {
	customerName := strings.TrimSpace(input.CustomerName)
	if customerName == "" {
		return domain.Order{}, domain.NewBadRequest(domain.CodeValidationError, "Customer name is required")
	}
	if len(input.Items) == 0 {
		return domain.Order{}, domain.NewBadRequest(domain.CodeValidationError, "Order must contain at least one item")
	}

	seenSKUs := make(map[string]struct{}, len(input.Items))
	normalizedItems := make([]domain.CreateOrderItemInput, 0, len(input.Items))
	skus := make([]string, 0, len(input.Items))

	for idx, item := range input.Items {
		sku := strings.TrimSpace(item.SKU)
		if sku == "" {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeValidationError,
				fmt.Sprintf("Item #%d is missing a SKU", idx+1),
			)
		}
		if item.Qty <= 0 {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeValidationError,
				fmt.Sprintf("Quantity for SKU %s must be a positive integer", sku),
			)
		}
		if _, exists := seenSKUs[sku]; exists {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeDuplicateOrderSKU,
				fmt.Sprintf("Duplicate SKU %s in order; combine quantities into a single line item", sku),
			)
		}
		seenSKUs[sku] = struct{}{}
		normalizedItems = append(normalizedItems, domain.CreateOrderItemInput{SKU: sku, Qty: item.Qty})
		skus = append(skus, sku)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Order{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock all referenced product rows in deterministic ID order to avoid deadlocks.
	lockedProducts, err := s.products.LockBySKUs(ctx, tx, skus)
	if err != nil {
		return domain.Order{}, err
	}

	bySKU := make(map[string]domain.Product, len(lockedProducts))
	for _, p := range lockedProducts {
		bySKU[p.SKU] = p
	}

	var total int64
	for _, item := range normalizedItems {
		prod, ok := bySKU[item.SKU]
		if !ok {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeUnknownSKU,
				fmt.Sprintf("Unknown SKU: %s", item.SKU),
			)
		}
		if !prod.IsActive {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeProductInactive,
				fmt.Sprintf("Product %s is inactive and cannot be ordered", prod.SKU),
			)
		}
		if prod.Stock < item.Qty {
			return domain.Order{}, domain.NewInsufficientStock(prod.SKU, item.Qty, prod.Stock)
		}

		lineTotal, ok := safeMulInt64(prod.Price, int64(item.Qty))
		if !ok {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeTotalOverflow,
				fmt.Sprintf("Line subtotal overflow for SKU %s", prod.SKU),
			)
		}
		nextTotal, ok := safeAddInt64(total, lineTotal)
		if !ok {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeTotalOverflow,
				"Order total exceeds maximum supported amount",
			)
		}
		total = nextTotal
	}

	order, err := s.orders.CreateOrder(ctx, tx, customerName, total)
	if err != nil {
		return domain.Order{}, err
	}

	order.Items = make([]domain.OrderItem, 0, len(normalizedItems))
	note := fmt.Sprintf("Sales order #%d", order.ID)

	for _, item := range normalizedItems {
		prod := bySKU[item.SKU]

		createdItem, err := s.orders.CreateOrderItem(ctx, tx, order.ID, prod.SKU, item.Qty, prod.Price)
		if err != nil {
			return domain.Order{}, err
		}
		createdItem.ProductName = prod.Name
		order.Items = append(order.Items, createdItem)

		if _, err := s.products.DeductStockGuarded(ctx, tx, prod.ID, item.Qty); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.Order{}, domain.NewInsufficientStock(prod.SKU, item.Qty, prod.Stock)
			}
			return domain.Order{}, err
		}

		if _, err := s.movements.Create(ctx, tx, prod.ID, domain.MovementTypeOut, item.Qty, note); err != nil {
			return domain.Order{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, fmt.Errorf("commit tx: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (domain.Order, error) {
	order, err := s.orders.GetByID(ctx, s.pool, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, domain.NewNotFound(fmt.Sprintf("Order #%d not found", id))
		}
		return domain.Order{}, err
	}

	rows, err := s.orders.ListItemsByOrderID(ctx, s.pool, order.ID)
	if err != nil {
		return domain.Order{}, err
	}

	order.Items = make([]domain.OrderItem, 0, len(rows))
	for _, r := range rows {
		order.Items = append(order.Items, r.Item)
	}
	return order, nil
}

func (s *OrderService) ListRecent(ctx context.Context, limit int) ([]domain.OrderSummary, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.orders.ListRecent(ctx, s.pool, limit)
}

func (s *OrderService) Cancel(ctx context.Context, id int64) (domain.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Order{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the order row first so concurrent cancellations serialize and restore stock at most once.
	order, err := s.orders.GetByIDForUpdate(ctx, tx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, domain.NewNotFound(fmt.Sprintf("Order #%d not found", id))
		}
		return domain.Order{}, err
	}

	if order.Status == domain.OrderStatusCancelled {
		return domain.Order{}, domain.NewConflict(
			domain.CodeOrderAlreadyCancelled,
			fmt.Sprintf("Order #%d has already been cancelled", order.ID),
		)
	}

	itemRows, err := s.orders.ListItemsByOrderID(ctx, tx, order.ID)
	if err != nil {
		return domain.Order{}, err
	}

	productIDs := make([]int64, 0, len(itemRows))
	for _, row := range itemRows {
		productIDs = append(productIDs, row.ProductID)
	}

	// Lock product rows in deterministic ID order consistent with order creation.
	lockedProducts, err := s.products.LockByIDs(ctx, tx, productIDs)
	if err != nil {
		return domain.Order{}, err
	}
	byID := make(map[int64]domain.Product, len(lockedProducts))
	for _, p := range lockedProducts {
		byID[p.ID] = p
	}

	note := fmt.Sprintf("Cancelled sales order #%d", order.ID)
	order.Items = make([]domain.OrderItem, 0, len(itemRows))

	for _, row := range itemRows {
		prod := byID[row.ProductID]
		if prod.Stock > math.MaxInt32-row.Item.Qty {
			return domain.Order{}, domain.NewBadRequest(
				domain.CodeValidationError,
				"Restored stock exceeds maximum supported quantity",
			)
		}
		if _, err := s.products.AddStock(ctx, tx, row.ProductID, row.Item.Qty); err != nil {
			return domain.Order{}, err
		}
		if _, err := s.movements.Create(ctx, tx, row.ProductID, domain.MovementTypeIn, row.Item.Qty, note); err != nil {
			return domain.Order{}, err
		}
		order.Items = append(order.Items, row.Item)
	}

	status, cancelledAt, err := s.orders.MarkCancelled(ctx, tx, order.ID)
	if err != nil {
		return domain.Order{}, err
	}
	order.Status = status
	order.CancelledAt = cancelledAt

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, fmt.Errorf("commit tx: %w", err)
	}

	return order, nil
}
