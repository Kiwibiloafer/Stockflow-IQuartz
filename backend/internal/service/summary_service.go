package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/domain"
	"stockflow/backend/internal/repository"
)

type SummaryService struct {
	pool    *pgxpool.Pool
	summary *repository.SummaryRepository
}

func NewSummaryService(pool *pgxpool.Pool, summary *repository.SummaryRepository) *SummaryService {
	return &SummaryService{
		pool:    pool,
		summary: summary,
	}
}

func (s *SummaryService) Get(ctx context.Context) (domain.InventorySummary, error) {
	return s.summary.Get(ctx, s.pool)
}
