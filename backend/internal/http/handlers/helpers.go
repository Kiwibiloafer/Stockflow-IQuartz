package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"stockflow/backend/internal/domain"
)

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	SKU       string `json:"sku,omitempty"`
	Available *int   `json:"available,omitempty"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("failed to encode json response", "error", err)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		WriteJSON(w, appErr.Status, ErrorEnvelope{
			Error: ErrorBody{
				Code:      appErr.Code,
				Message:   appErr.Message,
				SKU:       appErr.SKU,
				Available: appErr.Available,
			},
		})
		return
	}

	slog.Error("unhandled api error", "error", err)
	WriteJSON(w, http.StatusInternalServerError, ErrorEnvelope{
		Error: ErrorBody{
			Code:    domain.CodeInternalError,
			Message: "An unexpected internal error occurred",
		},
	})
}

// DecodeJSON parses a bounded JSON request body and rejects malformed payloads or type mismatches.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	const maxBodyBytes = 1 << 20 // 1 MiB
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var unmarshalTypeErr *json.UnmarshalTypeError
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &maxBytesErr):
			return domain.NewBadRequest(domain.CodeInvalidJSON, "Request body is too large")
		case errors.Is(err, io.EOF):
			return domain.NewBadRequest(domain.CodeInvalidJSON, "Request body must not be empty")
		case errors.As(err, &syntaxErr):
			return domain.NewBadRequest(domain.CodeInvalidJSON, "Request body contains malformed JSON")
		case errors.As(err, &unmarshalTypeErr):
			if unmarshalTypeErr.Field != "" {
				return domain.NewBadRequest(
					domain.CodeValidationError,
					fmt.Sprintf("Field '%s' must be a valid %s", unmarshalTypeErr.Field, friendlyGoType(unmarshalTypeErr.Type.String())),
				)
			}
			return domain.NewBadRequest(domain.CodeInvalidJSON, "Request body contains an invalid value type")
		default:
			return domain.NewBadRequest(domain.CodeInvalidJSON, "Invalid JSON payload")
		}
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return domain.NewBadRequest(domain.CodeInvalidJSON, "Request body must contain a single JSON object")
	}

	return nil
}

func friendlyGoType(goType string) string {
	switch goType {
	case "int", "int64", "*int", "*int64":
		return "integer"
	case "bool", "*bool":
		return "boolean"
	case "string", "*string":
		return "string"
	default:
		return goType
	}
}

func ParsePositiveID(r *http.Request, param string) (int64, error) {
	raw := r.PathValue(param)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.NewBadRequest(domain.CodeInvalidID, fmt.Sprintf("Invalid %s: must be a positive integer", param))
	}
	return id, nil
}
