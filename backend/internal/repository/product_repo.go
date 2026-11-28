package repository

import (
	"context"
	"fmt"
	"strings"

	"stockflow/backend/internal/domain"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func escapeLike(input string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(input)
}

func (r *ProductRepository) List(ctx context.Context, db DBTX, filter domain.ProductListFilter) ([]domain.Product, int64, error) {
	var conditions []string
	var args []any

	if filter.Search != "" {
		args = append(args, "%"+escapeLike(filter.Search)+"%")
		placeholder := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions, fmt.Sprintf("(p.sku ILIKE %s ESCAPE '\\' OR p.name ILIKE %s ESCAPE '\\')", placeholder, placeholder))
	}

	switch filter.Status {
	case "active":
		conditions = append(conditions, "p.is_active = TRUE")
	case "inactive":
		conditions = append(conditions, "p.is_active = FALSE")
	case "low_stock":
		args = append(args, domain.LowStockThreshold)
		conditions = append(conditions, fmt.Sprintf("p.stock <= $%d", len(args)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countSQL := "SELECT COUNT(*) FROM products p " + whereClause
	if err := db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	listArgs := append(append([]any{}, args...), filter.Limit, offset)

	listSQL := fmt.Sprintf(`
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			lm.last_movement_at,
			p.created_at,
			p.updated_at
		FROM products p
		LEFT JOIN (
			SELECT product_id, MAX(created_at) AS last_movement_at
			FROM stock_movements
			GROUP BY product_id
		) lm ON lm.product_id = p.id
		%s
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, limitPos, offsetPos)

	rows, err := db.Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.LastMovementAt,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}

	return products, total, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, db DBTX, id int64) (domain.Product, error) {
	const query = `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			(SELECT MAX(m.created_at) FROM stock_movements m WHERE m.product_id = p.id) AS last_movement_at,
			p.created_at,
			p.updated_at
		FROM products p
		WHERE p.id = $1
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.LastMovementAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

func (r *ProductRepository) GetByIDForUpdate(ctx context.Context, db DBTX, id int64) (domain.Product, error) {
	const query = `
		SELECT id, sku, name, price, stock, is_active, created_at, updated_at
		FROM products
		WHERE id = $1
		FOR UPDATE
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

// LockBySKUs acquires row-level locks in deterministic ID order to minimize deadlock risk.
func (r *ProductRepository) LockBySKUs(ctx context.Context, db DBTX, skus []string) ([]domain.Product, error) {
	const query = `
		SELECT id, sku, name, price, stock, is_active, created_at, updated_at
		FROM products
		WHERE sku = ANY($1)
		ORDER BY id ASC
		FOR UPDATE
	`

	rows, err := db.Query(ctx, query, skus)
	if err != nil {
		return nil, fmt.Errorf("lock products by sku: %w", err)
	}
	defer rows.Close()

	products := make([]domain.Product, 0, len(skus))
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan locked product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked products: %w", err)
	}
	return products, nil
}

// LockByIDs acquires row-level locks in deterministic ID order.
func (r *ProductRepository) LockByIDs(ctx context.Context, db DBTX, ids []int64) ([]domain.Product, error) {
	const query = `
		SELECT id, sku, name, price, stock, is_active, created_at, updated_at
		FROM products
		WHERE id = ANY($1)
		ORDER BY id ASC
		FOR UPDATE
	`

	rows, err := db.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("lock products by id: %w", err)
	}
	defer rows.Close()

	products := make([]domain.Product, 0, len(ids))
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan locked product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked products: %w", err)
	}
	return products, nil
}

func (r *ProductRepository) Create(ctx context.Context, db DBTX, input domain.CreateProductInput) (domain.Product, error) {
	const query = `
		INSERT INTO products (sku, name, price, stock, is_active)
		VALUES ($1, $2, $3, 0, $4)
		RETURNING id, sku, name, price, stock, is_active, created_at, updated_at
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, input.SKU, input.Name, input.Price, input.IsActive).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

func (r *ProductRepository) Update(ctx context.Context, db DBTX, id int64, name string, price int64, isActive bool) (domain.Product, error) {
	const query = `
		UPDATE products
		SET name = $1, price = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id, sku, name, price, stock, is_active, created_at, updated_at
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, name, price, isActive, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

func (r *ProductRepository) HasHistory(ctx context.Context, db DBTX, productID int64, sku string) (bool, error) {
	const query = `
		SELECT (
			EXISTS (SELECT 1 FROM stock_movements WHERE product_id = $1)
			OR
			EXISTS (SELECT 1 FROM sales_order_items WHERE sku = $2)
		)
	`

	var hasHistory bool
	err := db.QueryRow(ctx, query, productID, sku).Scan(&hasHistory)
	return hasHistory, err
}

func (r *ProductRepository) Delete(ctx context.Context, db DBTX, id int64) (bool, error) {
	tag, err := db.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *ProductRepository) AddStock(ctx context.Context, db DBTX, id int64, qty int) (domain.Product, error) {
	const query = `
		UPDATE products
		SET stock = stock + $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, sku, name, price, stock, is_active, created_at, updated_at
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, qty, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

// DeductStockGuarded decrements stock only if sufficient quantity exists.
func (r *ProductRepository) DeductStockGuarded(ctx context.Context, db DBTX, id int64, qty int) (domain.Product, error) {
	const query = `
		UPDATE products
		SET stock = stock - $1, updated_at = NOW()
		WHERE id = $2 AND stock >= $1
		RETURNING id, sku, name, price, stock, is_active, created_at, updated_at
	`

	var p domain.Product
	err := db.QueryRow(ctx, query, qty, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}
