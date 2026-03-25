package handler

import (
	"context"
	"fmt"
	"time"
)

// RecordStore defines the database interface for record operations.
type RecordStore interface {
	GetRecord(ctx context.Context, id string) (interface{}, error)
	InsertRecord(ctx context.Context, r interface{}) error
	ListRecords(ctx context.Context, limit, offset int) ([]interface{}, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

// RecordHandler implements the gRPC record service.
type RecordHandler struct {
	store     RecordStore
	timeout   time.Duration
}

// NewRecordHandler creates a new gRPC record handler.
func NewRecordHandler(store RecordStore, timeout time.Duration) *RecordHandler {
	return &RecordHandler{
		store:   store,
		timeout: timeout,
	}
}

// GetRecord retrieves a single record by ID via gRPC.
func (h *RecordHandler) GetRecord(ctx context.Context, id string) (interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	record, err := h.store.GetRecord(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting record: %w", err)
	}
	if record == nil {
		return nil, fmt.Errorf("record %s not found", id)
	}
	return record, nil
}

// ListRecords returns a paginated list of records via gRPC.
func (h *RecordHandler) ListRecords(ctx context.Context, limit, offset int) ([]interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	records, err := h.store.ListRecords(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing records: %w", err)
	}
	return records, nil
}

// CreateRecord inserts a new record via gRPC.
func (h *RecordHandler) CreateRecord(ctx context.Context, record interface{}) (interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	if err := h.store.InsertRecord(ctx, record); err != nil {
		return nil, fmt.Errorf("creating record: %w", err)
	}
	return record, nil
}
