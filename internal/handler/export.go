package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// Exporter defines the interface for data export operations.
type Exporter interface {
	Export(ctx context.Context, req *model.ExportRequest) (*model.ExportResponse, error)
}

// ExportHandler handles data export requests.
type ExportHandler struct {
	exporter Exporter
}

// NewExportHandler creates a new handler for data export endpoints.
func NewExportHandler(exporter Exporter) *ExportHandler {
	return &ExportHandler{exporter: exporter}
}

// Export handles POST /api/v1/export requests.
// This is a public API endpoint for data export with flexible querying.
func (h *ExportHandler) Export(w http.ResponseWriter, r *http.Request) {
	var req model.ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Table == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "table is required"})
		return
	}

	if req.Limit <= 0 {
		req.Limit = 1000
	}

	result, err := h.exporter.Export(r.Context(), &req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}
