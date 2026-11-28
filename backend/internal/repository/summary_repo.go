package repository

import (
	"context"
	"fmt"

	"stockflow/backend/internal/domain"
)

type SummaryRepository struct{}

func NewSummaryRepository() *SummaryRepository {
	return &SummaryRepository{}
}

func (r *SummaryRepository) Get(ctx context.Context, db DBTX) (domain.InventorySummary, error) {
	const query = `
		SELECT
			COUNT(*)::BIGINT AS total_products,
			COUNT(*) FILTER (WHERE is_active)::BIGINT AS active_products,
			COALESCE(SUM(price::NUMERIC * stock::NUMERIC), 0)::BIGINT AS total_stock_value,
			COUNT(*) FILTER (WHERE stock <= $1)::BIGINT AS low_stock_products
		FROM products
	`

	var s domain.InventorySummary
	if err := db.QueryRow(ctx, query, domain.LowStockThreshold).Scan(
		&s.TotalProducts,
		&s.ActiveProducts,
		&s.TotalStockValue,
		&s.LowStockProducts,
	); err != nil {
		return domain.InventorySummary{}, fmt.Errorf("query summary: %w", err)
	}

	return s, nil
}
