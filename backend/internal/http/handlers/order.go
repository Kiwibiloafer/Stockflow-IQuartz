package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"stockflow/backend/internal/domain"
	"stockflow/backend/internal/service"
)

type OrderHandler struct {
	orders *service.OrderService
}

func NewOrderHandler(orders *service.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

type createOrderItemRequest struct {
	SKU string `json:"sku"`
	Qty *int   `json:"qty"`
}

type createOrderRequest struct {
	CustomerName string                   `json:"customer_name"`
	Customer     string                   `json:"customer"`
	Items        []createOrderItemRequest `json:"items"`
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, err)
		return
	}

	customerName := strings.TrimSpace(req.CustomerName)
	if customerName == "" {
		customerName = strings.TrimSpace(req.Customer)
	}

	items := make([]domain.CreateOrderItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		qty := 0
		if it.Qty != nil {
			qty = *it.Qty
		}
		items = append(items, domain.CreateOrderItemInput{
			SKU: it.SKU,
			Qty: qty,
		})
	}

	created, err := h.orders.Create(r.Context(), domain.CreateOrderInput{
		CustomerName: customerName,
		Items:        items,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	order, err := h.orders.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) ListRecent(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 || parsed > 100 {
			WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Query parameter 'limit' must be an integer between 1 and 100"))
			return
		}
		limit = parsed
	}

	orders, err := h.orders.ListRecent(r.Context(), limit)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": orders})
}

func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	cancelled, err := h.orders.Cancel(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, cancelled)
}
