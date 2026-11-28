package handlers

import (
	"net/http"

	"stockflow/backend/internal/service"
)

type SummaryHandler struct {
	summary *service.SummaryService
}

func NewSummaryHandler(summary *service.SummaryService) *SummaryHandler {
	return &SummaryHandler{summary: summary}
}

func (h *SummaryHandler) Get(w http.ResponseWriter, r *http.Request) {
	result, err := h.summary.Get(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}
