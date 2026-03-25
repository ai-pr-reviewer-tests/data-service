package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type RecordService interface {
	GetRecord(ctx context.Context, id string) (*model.Record, error)
	InsertRecord(ctx context.Context, r *model.Record) error
	ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error)
}

type Processor interface {
	Execute(ctx context.Context, recordID string) (*model.ProcessingResult, error)
}

type Handler struct {
	records   RecordService
	processor Processor
}

// New creates a new Handler with the given record service and processor.
func New(records RecordService, processor Processor) *Handler {
	return &Handler{
		records:   records,
		processor: processor,
	}
}

// RegisterRoutes registers all HTTP routes on the given router.
func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/api/v1/records", h.ListRecords).Methods("GET")
	r.HandleFunc("/api/v1/records/{id}", h.GetRecord).Methods("GET")
	r.HandleFunc("/api/v1/records", h.CreateRecord).Methods("POST")
	r.HandleFunc("/api/v1/records/{id}/process", h.ProcessRecord).Methods("POST")
	r.HandleFunc("/health", h.Health).Methods("GET")
}

// Health returns the service health status.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GetRecord retrieves a single record by ID.
func (h *Handler) GetRecord(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	record, err := h.records.GetRecord(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if record == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "record not found"})
		return
	}
	writeJSON(w, http.StatusOK, record)
}

// ListRecords returns a paginated list of records.
func (h *Handler) ListRecords(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	records, err := h.records.ListRecords(r.Context(), limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, records)
}

// CreateRecord creates a new record from the request body.
func (h *Handler) CreateRecord(w http.ResponseWriter, r *http.Request) {
	var record model.Record
	if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := h.records.InsertRecord(r.Context(), &record); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

// ProcessRecord triggers the processing pipeline for the given record.
func (h *Handler) ProcessRecord(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	result, err := h.processor.Execute(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
