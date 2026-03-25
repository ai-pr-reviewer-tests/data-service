package processor

import (
	"context"
	"testing"
	"time"
)

func TestNewWorkerPool(t *testing.T) {
	p := NewPipeline(nil, 30*time.Second)
	wp := NewWorkerPool(p, 4)
	if wp.numWorkers != 4 {
		t.Errorf("expected 4 workers, got %d", wp.numWorkers)
	}
}

func TestWorkerPoolStats(t *testing.T) {
	p := NewPipeline(nil, 30*time.Second)
	wp := NewWorkerPool(p, 2)
	processed, failed := wp.Stats()
	if processed != 0 || failed != 0 {
		t.Errorf("expected 0/0, got %d/%d", processed, failed)
	}
}

func TestWorkerPoolStart(t *testing.T) {
	p := NewPipeline(nil, 30*time.Second)
	wp := NewWorkerPool(p, 2)
	ctx, cancel := context.WithCancel(context.Background())
	wp.Start(ctx)
	// Workers should be running — no way to verify without submitting jobs
	cancel()
}
