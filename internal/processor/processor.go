package processor

import (
	"context"
	"fmt"
	"time"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type RecordStore interface {
	GetRecord(ctx context.Context, id string) (*model.Record, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

type Pipeline struct {
	store   RecordStore
	stages  []Stage
	timeout time.Duration
}

type Stage struct {
	Name    string
	Process func(ctx context.Context, r *model.Record) error
}

// NewPipeline creates a new processing pipeline with the given store and timeout.
func NewPipeline(store RecordStore, timeout time.Duration) *Pipeline {
	p := &Pipeline{
		store:   store,
		timeout: timeout,
	}
	p.stages = []Stage{
		{Name: "validate", Process: p.validate},
		{Name: "transform", Process: p.transform},
		{Name: "enrich", Process: p.enrich},
	}
	return p
}

// Execute runs all pipeline stages on the given record and returns the result.
func (p *Pipeline) Execute(ctx context.Context, recordID string) (*model.ProcessingResult, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	record, err := p.store.GetRecord(ctx, recordID)
	if err != nil {
		return nil, fmt.Errorf("fetching record: %w", err)
	}
	if record == nil {
		return nil, fmt.Errorf("record %s not found", recordID)
	}

	if err := p.store.UpdateStatus(ctx, recordID, "processing"); err != nil {
		return nil, fmt.Errorf("updating status to processing: %w", err)
	}

	start := time.Now()
	for _, stage := range p.stages {
		if err := stage.Process(ctx, record); err != nil {
			_ = p.store.UpdateStatus(ctx, recordID, "failed")
			return &model.ProcessingResult{
				RecordID: recordID,
				Success:  false,
				Message:  fmt.Sprintf("stage %s failed: %v", stage.Name, err),
				Duration: time.Since(start).Milliseconds(),
			}, nil
		}
	}

	if err := p.store.UpdateStatus(ctx, recordID, "completed"); err != nil {
		return nil, fmt.Errorf("updating status to completed: %w", err)
	}

	return &model.ProcessingResult{
		RecordID: recordID,
		Success:  true,
		Message:  "processing completed",
		Duration: time.Since(start).Milliseconds(),
	}, nil
}

func (p *Pipeline) validate(ctx context.Context, r *model.Record) error {
	if len(r.Payload) == 0 {
		return fmt.Errorf("empty payload")
	}
	if r.Source == "" {
		return fmt.Errorf("missing source")
	}
	return nil
}

func (p *Pipeline) transform(ctx context.Context, r *model.Record) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	// Transform logic would go here
	return nil
}

func (p *Pipeline) enrich(ctx context.Context, r *model.Record) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	// Enrichment logic would go here
	return nil
}
