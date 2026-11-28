package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/domain"
	"stockflow/backend/internal/http/handlers"
	"stockflow/backend/internal/http/middleware"
	"stockflow/backend/internal/repository"
	"stockflow/backend/internal/service"
)

// NewRouter wires repositories, services, handlers, and middleware into an http.Handler.
func NewRouter(pool *pgxpool.Pool) http.Handler {
	productRepo := repository.NewProductRepository()
	movementRepo := repository.NewMovementRepository()
	orderRepo := repository.NewOrderRepository()
	summaryRepo := repository.NewSummaryRepository()

	productSvc := service.NewProductService(pool, productRepo, movementRepo)
	orderSvc := service.NewOrderService(pool, productRepo, movementRepo, orderRepo)
	summarySvc := service.NewSummaryService(pool, summaryRepo)

	healthHandler := handlers.NewHealthHandler(pool)
	productHandler := handlers.NewProductHandler(productSvc)
	orderHandler := handlers.NewOrderHandler(orderSvc)
	summaryHandler := handlers.NewSummaryHandler(summarySvc)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", healthHandler.Check)
	mux.HandleFunc("GET /api/summary", summaryHandler.Get)

	mux.HandleFunc("GET /api/products", productHandler.List)
	mux.HandleFunc("POST /api/products", productHandler.Create)
	mux.HandleFunc("PUT /api/products/{id}", productHandler.Update)
	mux.HandleFunc("DELETE /api/products/{id}", productHandler.Delete)
	mux.HandleFunc("POST /api/products/{id}/stock", productHandler.AdjustStock)
	mux.HandleFunc("GET /api/products/{id}/movements", productHandler.ListMovements)

	mux.HandleFunc("GET /api/orders", orderHandler.ListRecent)
	mux.HandleFunc("POST /api/orders", orderHandler.Create)
	mux.HandleFunc("GET /api/orders/{id}", orderHandler.GetByID)
	mux.HandleFunc("POST /api/orders/{id}/cancel", orderHandler.Cancel)

	// Return structured JSON 404 for unknown API paths.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		handlers.WriteError(w, domain.NewNotFound("Endpoint not found"))
	})

	return middleware.Recover(middleware.RequestLogger(mux))
}
