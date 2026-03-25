package handler

import (
	"context"
	"fmt"
	"time"
)

// Processor defines the interface for record processing via gRPC.
type Processor interface {
	Execute(ctx context.Context, recordID string) (interface{}, error)
}

// ProcessingHandler handles gRPC processing requests.
type ProcessingHandler struct {
	processor Processor
	timeout   time.Duration
}

// NewProcessingHandler creates a new processing handler.
func NewProcessingHandler(processor Processor, timeout time.Duration) *ProcessingHandler {
	return &ProcessingHandler{
		processor: processor,
		timeout:   timeout,
	}
}

// ProcessRecord processes a single record through the pipeline via gRPC.
func (h *ProcessingHandler) ProcessRecord(ctx context.Context, id string) (interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	result, err := h.processor.Execute(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("processing record %s: %w", id, err)
	}
	return result, nil
}

// BatchProcess processes multiple records via gRPC.
func (h *ProcessingHandler) BatchProcess(ctx context.Context, ids []string) ([]interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout*time.Duration(len(ids)))
	defer cancel()

	var results []interface{}
	for _, id := range ids {
		result, err := h.processor.Execute(ctx, id)
		if err != nil {
			results = append(results, map[string]interface{}{
				"record_id": id,
				"success":   false,
				"message":   err.Error(),
			})
			continue
		}
		results = append(results, result)
	}
	return results, nil
}
