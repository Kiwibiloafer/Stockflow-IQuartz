package domain

import "time"

const (
	MovementTypeIn  = "in"
	MovementTypeOut = "out"

	OrderStatusCreated   = "CREATED"
	OrderStatusCancelled = "CANCELLED"

	LowStockThreshold = 10
)

type Product struct {
	ID             int64      `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int64      `json:"price"`
	Stock          int        `json:"stock"`
	IsActive       bool       `json:"is_active"`
	LastMovementAt *time.Time `json:"last_movement_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type ProductListFilter struct {
	Search string
	Status string // "", "all", "active", "inactive", "low_stock"
	Page   int
	Limit  int
}

type ProductListResult struct {
	Data  []Product `json:"data"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int64     `json:"total"`
}

type CreateProductInput struct {
	SKU      string
	Name     string
	Price    int64
	IsActive bool
}

type UpdateProductInput struct {
	SKU      *string
	Name     string
	Price    int64
	IsActive bool
}

type StockMovement struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int       `json:"qty"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type AdjustStockInput struct {
	Type string
	Qty  int
	Note string
}

type AdjustStockResult struct {
	Product  Product       `json:"product"`
	Movement StockMovement `json:"movement"`
}

type CreateOrderItemInput struct {
	SKU string
	Qty int
}

type CreateOrderInput struct {
	CustomerName string
	Items        []CreateOrderItemInput
}

type OrderItem struct {
	ID          int64  `json:"id"`
	OrderID     int64  `json:"order_id"`
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
	UnitPrice   int64  `json:"unit_price"`
	Subtotal    int64  `json:"subtotal"`
}

type Order struct {
	ID           int64       `json:"id"`
	CustomerName string      `json:"customer_name"`
	Status       string      `json:"status"`
	Total        int64       `json:"total"`
	Items        []OrderItem `json:"items"`
	CreatedAt    time.Time   `json:"created_at"`
	CancelledAt  *time.Time  `json:"cancelled_at"`
}

type OrderSummary struct {
	ID           int64      `json:"id"`
	CustomerName string     `json:"customer_name"`
	Status       string     `json:"status"`
	Total        int64      `json:"total"`
	ItemCount    int        `json:"item_count"`
	CreatedAt    time.Time  `json:"created_at"`
	CancelledAt  *time.Time `json:"cancelled_at"`
}

type InventorySummary struct {
	TotalProducts    int64 `json:"total_products"`
	ActiveProducts   int64 `json:"active_products"`
	TotalStockValue  int64 `json:"total_stock_value"`
	LowStockProducts int64 `json:"low_stock_products"`
}
