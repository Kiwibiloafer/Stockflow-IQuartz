package repository

import (
	"context"
	"fmt"
	"time"

	"stockflow/backend/internal/domain"
)

type MovementRepository struct{}

func NewMovementRepository() *MovementRepository {
	return &MovementRepository{}
}

func (r *MovementRepository) Create(ctx context.Context, db DBTX, productID int64, movementType string, qty int, note string) (domain.StockMovement, error) {
	const query = `
		INSERT INTO stock_movements (product_id, type, qty, note)
		VALUES ($1, $2, $3, $4)
		RETURNING id, product_id, type, qty, note, created_at
	`

	var m domain.StockMovement
	err := db.QueryRow(ctx, query, productID, movementType, qty, note).Scan(
		&m.ID,
		&m.ProductID,
		&m.Type,
		&m.Qty,
		&m.Note,
		&m.CreatedAt,
	)
	return m, err
}

func (r *MovementRepository) ListByProductID(ctx context.Context, db DBTX, productID int64) ([]domain.StockMovement, error) {
	const query = `
		SELECT id, product_id, type, qty, note, created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC
	`

	rows, err := db.Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("query movements: %w", err)
	}
	defer rows.Close()

	movements := make([]domain.StockMovement, 0)
	for rows.Next() {
		var m domain.StockMovement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan movement: %w", err)
		}
		movements = append(movements, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movements: %w", err)
	}

	return movements, nil
}

func (r *MovementRepository) GetLastMovementAt(ctx context.Context, db DBTX, productID int64) (*time.Time, error) {
	var last *time.Time
	err := db.QueryRow(ctx, "SELECT MAX(created_at) FROM stock_movements WHERE product_id = $1", productID).Scan(&last)
	return last, err
}
