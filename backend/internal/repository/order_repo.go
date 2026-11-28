package repository

import (
	"context"
	"fmt"
	"time"

	"stockflow/backend/internal/domain"
)

type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

// OrderItemWithProduct includes the referenced product_id for transactional stock restoration.
type OrderItemWithProduct struct {
	Item      domain.OrderItem
	ProductID int64
}

func (r *OrderRepository) CreateOrder(ctx context.Context, db DBTX, customerName string, total int64) (domain.Order, error) {
	const query = `
		INSERT INTO sales_orders (customer_name, status, total)
		VALUES ($1, $2, $3)
		RETURNING id, customer_name, status, total, created_at, cancelled_at
	`

	var o domain.Order
	err := db.QueryRow(ctx, query, customerName, domain.OrderStatusCreated, total).Scan(
		&o.ID,
		&o.CustomerName,
		&o.Status,
		&o.Total,
		&o.CreatedAt,
		&o.CancelledAt,
	)
	return o, err
}

func (r *OrderRepository) CreateOrderItem(ctx context.Context, db DBTX, orderID int64, sku string, qty int, unitPrice int64) (domain.OrderItem, error) {
	const query = `
		INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
		VALUES ($1, $2, $3, $4)
		RETURNING id, order_id, sku, qty, unit_price
	`

	var item domain.OrderItem
	err := db.QueryRow(ctx, query, orderID, sku, qty, unitPrice).Scan(
		&item.ID,
		&item.OrderID,
		&item.SKU,
		&item.Qty,
		&item.UnitPrice,
	)
	item.Subtotal = int64(item.Qty) * item.UnitPrice
	return item, err
}

func (r *OrderRepository) GetByID(ctx context.Context, db DBTX, id int64) (domain.Order, error) {
	const query = `
		SELECT id, customer_name, status, total, created_at, cancelled_at
		FROM sales_orders
		WHERE id = $1
	`

	var o domain.Order
	err := db.QueryRow(ctx, query, id).Scan(
		&o.ID,
		&o.CustomerName,
		&o.Status,
		&o.Total,
		&o.CreatedAt,
		&o.CancelledAt,
	)
	return o, err
}

func (r *OrderRepository) GetByIDForUpdate(ctx context.Context, db DBTX, id int64) (domain.Order, error) {
	const query = `
		SELECT id, customer_name, status, total, created_at, cancelled_at
		FROM sales_orders
		WHERE id = $1
		FOR UPDATE
	`

	var o domain.Order
	err := db.QueryRow(ctx, query, id).Scan(
		&o.ID,
		&o.CustomerName,
		&o.Status,
		&o.Total,
		&o.CreatedAt,
		&o.CancelledAt,
	)
	return o, err
}

func (r *OrderRepository) ListItemsByOrderID(ctx context.Context, db DBTX, orderID int64) ([]OrderItemWithProduct, error) {
	const query = `
		SELECT i.id, i.order_id, i.sku, p.id AS product_id, p.name AS product_name, i.qty, i.unit_price
		FROM sales_order_items i
		JOIN products p ON p.sku = i.sku
		WHERE i.order_id = $1
		ORDER BY i.id ASC
	`

	rows, err := db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	items := make([]OrderItemWithProduct, 0)
	for rows.Next() {
		var row OrderItemWithProduct
		if err := rows.Scan(
			&row.Item.ID,
			&row.Item.OrderID,
			&row.Item.SKU,
			&row.ProductID,
			&row.Item.ProductName,
			&row.Item.Qty,
			&row.Item.UnitPrice,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		row.Item.Subtotal = int64(row.Item.Qty) * row.Item.UnitPrice
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return items, nil
}

func (r *OrderRepository) MarkCancelled(ctx context.Context, db DBTX, orderID int64) (string, *time.Time, error) {
	const query = `
		UPDATE sales_orders
		SET status = $1, cancelled_at = NOW()
		WHERE id = $2
		RETURNING status, cancelled_at
	`

	var status string
	var cancelledAt *time.Time
	err := db.QueryRow(ctx, query, domain.OrderStatusCancelled, orderID).Scan(&status, &cancelledAt)
	return status, cancelledAt, err
}

func (r *OrderRepository) ListRecent(ctx context.Context, db DBTX, limit int) ([]domain.OrderSummary, error) {
	const query = `
		SELECT
			o.id,
			o.customer_name,
			o.status,
			o.total,
			COUNT(i.id)::INT AS item_count,
			o.created_at,
			o.cancelled_at
		FROM sales_orders o
		LEFT JOIN sales_order_items i ON i.order_id = o.id
		GROUP BY o.id
		ORDER BY o.created_at DESC, o.id DESC
		LIMIT $1
	`

	rows, err := db.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent orders: %w", err)
	}
	defer rows.Close()

	orders := make([]domain.OrderSummary, 0)
	for rows.Next() {
		var s domain.OrderSummary
		if err := rows.Scan(
			&s.ID,
			&s.CustomerName,
			&s.Status,
			&s.Total,
			&s.ItemCount,
			&s.CreatedAt,
			&s.CancelledAt,
		); err != nil {
			return nil, fmt.Errorf("scan order summary: %w", err)
		}
		orders = append(orders, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order summaries: %w", err)
	}

	return orders, nil
}
