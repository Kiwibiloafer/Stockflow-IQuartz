package domain

import (
	"fmt"
	"net/http"
)

// Standard application error codes returned in the API error envelope.
const (
	CodeValidationError       = "VALIDATION_ERROR"
	CodeInvalidJSON           = "INVALID_JSON"
	CodeInvalidID             = "INVALID_ID"
	CodeNotFound              = "NOT_FOUND"
	CodeDuplicateSKU          = "DUPLICATE_SKU"
	CodeSKUImmutable          = "SKU_IMMUTABLE"
	CodeProductHasHistory     = "PRODUCT_HAS_HISTORY"
	CodeInsufficientStock     = "INSUFFICIENT_STOCK"
	CodeUnknownSKU            = "UNKNOWN_SKU"
	CodeDuplicateOrderSKU     = "DUPLICATE_ORDER_SKU"
	CodeProductInactive       = "PRODUCT_INACTIVE"
	CodeOrderAlreadyCancelled = "ORDER_ALREADY_CANCELLED"
	CodeTotalOverflow         = "TOTAL_OVERFLOW"
	CodeInternalError         = "INTERNAL_ERROR"
)

// AppError represents a domain or validation error that maps cleanly to an HTTP response.
type AppError struct {
	Status    int
	Code      string
	Message   string
	SKU       string
	Available *int
}

func (e *AppError) Error() string {
	return e.Message
}

func NewBadRequest(code, message string) *AppError {
	return &AppError{
		Status:  http.StatusBadRequest,
		Code:    code,
		Message: message,
	}
}

func NewNotFound(message string) *AppError {
	return &AppError{
		Status:  http.StatusNotFound,
		Code:    CodeNotFound,
		Message: message,
	}
}

func NewConflict(code, message string) *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    code,
		Message: message,
	}
}

func NewInsufficientStock(sku string, requested, available int) *AppError {
	avail := available
	return &AppError{
		Status:    http.StatusConflict,
		Code:      CodeInsufficientStock,
		Message:   fmt.Sprintf("Insufficient stock for SKU %s: requested %d, available %d", sku, requested, available),
		SKU:       sku,
		Available: &avail,
	}
}
