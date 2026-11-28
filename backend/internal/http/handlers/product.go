package handlers

import (
	"net/http"
	"strconv"

	"stockflow/backend/internal/domain"
	"stockflow/backend/internal/service"
)

type ProductHandler struct {
	products *service.ProductService
}

func NewProductHandler(products *service.ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

type createProductRequest struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int64 `json:"price"`
	IsActive *bool  `json:"is_active"`
	Stock    *int   `json:"stock"`
}

type updateProductRequest struct {
	SKU      *string `json:"sku"`
	Name     string  `json:"name"`
	Price    *int64  `json:"price"`
	IsActive *bool   `json:"is_active"`
	Stock    *int    `json:"stock"`
}

type adjustStockRequest struct {
	Type string `json:"type"`
	Qty  *int   `json:"qty"`
	Note string `json:"note"`
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.ProductListFilter{
		Search: q.Get("search"),
		Status: q.Get("status"),
		Page:   1,
		Limit:  10,
	}

	if rawPage := q.Get("page"); rawPage != "" {
		page, err := strconv.Atoi(rawPage)
		if err != nil || page <= 0 {
			WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Query parameter 'page' must be a positive integer"))
			return
		}
		filter.Page = page
	}

	if rawLimit := q.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit <= 0 || limit > 100 {
			WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Query parameter 'limit' must be an integer between 1 and 100"))
			return
		}
		filter.Limit = limit
	}

	result, err := h.products.List(r.Context(), filter)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, err)
		return
	}

	if req.Price == nil {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Price is required and must be a non-negative integer"))
		return
	}
	if req.Stock != nil && *req.Stock != 0 {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Initial stock cannot be set directly; use the stock adjustment endpoint"))
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	created, err := h.products.Create(r.Context(), domain.CreateProductInput{
		SKU:      req.SKU,
		Name:     req.Name,
		Price:    *req.Price,
		IsActive: isActive,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var req updateProductRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, err)
		return
	}

	if req.Stock != nil {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Stock can only be changed through the stock adjustment endpoint"))
		return
	}
	if req.Price == nil {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Price is required and must be a non-negative integer"))
		return
	}
	if req.IsActive == nil {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Field 'is_active' is required"))
		return
	}

	updated, err := h.products.Update(r.Context(), id, domain.UpdateProductInput{
		SKU:      req.SKU,
		Name:     req.Name,
		Price:    *req.Price,
		IsActive: *req.IsActive,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if err := h.products.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var req adjustStockRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, err)
		return
	}

	if req.Qty == nil {
		WriteError(w, domain.NewBadRequest(domain.CodeValidationError, "Quantity is required and must be a positive integer"))
		return
	}

	result, err := h.products.AdjustStock(r.Context(), id, domain.AdjustStockInput{
		Type: req.Type,
		Qty:  *req.Qty,
		Note: req.Note,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

func (h *ProductHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePositiveID(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	movements, err := h.products.ListMovements(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": movements})
}
