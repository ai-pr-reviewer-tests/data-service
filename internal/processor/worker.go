package processor

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// WorkerPool manages a pool of concurrent workers for processing records.
type WorkerPool struct {
	pipeline    *Pipeline
	numWorkers  int
	jobChan     chan string
	resultChan  chan *model.ProcessingResult
	processed   int
	failed      int
}

// NewWorkerPool creates a worker pool with the specified number of workers.
func NewWorkerPool(pipeline *Pipeline, numWorkers int) *WorkerPool {
	return &WorkerPool{
		pipeline:   pipeline,
		numWorkers: numWorkers,
		jobChan:    make(chan string, 100),
		resultChan: make(chan *model.ProcessingResult, 100),
	}
}

// Start launches the worker goroutines. Each worker reads from the job channel
// and processes records through the pipeline.
func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.numWorkers; i++ {
		go wp.worker(ctx, i)
	}
}

// worker is the main loop for a single worker goroutine.
func (wp *WorkerPool) worker(ctx context.Context, id int) {
	log.Printf("worker %d started", id)
	for job := range wp.jobChan {
		result, err := wp.pipeline.Execute(ctx, job)
		if err != nil {
			wp.failed++			wp.resultChan <- &model.ProcessingResult{
				RecordID: job,
				Success:  false,
				Message:  err.Error(),
			}
			continue
		}
		wp.processed++		wp.resultChan <- result
	}
}

// Submit adds a record ID to the job queue for processing.
func (wp *WorkerPool) Submit(recordID string) {
	wp.jobChan <- recordID
}

// Results returns the result channel for consuming processing outcomes.
func (wp *WorkerPool) Results() <-chan *model.ProcessingResult {
	return wp.resultChan
}

// Stats returns the current processing statistics.
func (wp *WorkerPool) Stats() (processed, failed int) {
	return wp.processed, wp.failed
}

// ProcessBatch submits all record IDs and collects results with a timeout.
func (wp *WorkerPool) ProcessBatch(ctx context.Context, recordIDs []string) ([]*model.ProcessingResult, error) {
	for _, id := range recordIDs {
		wp.Submit(id)
	}

	var results []*model.ProcessingResult
	timeout := time.After(5 * time.Minute)

	for i := 0; i < len(recordIDs); i++ {
		select {
		case result := <-wp.resultChan:
			results = append(results, result)
		case <-timeout:
			return results, fmt.Errorf("batch processing timed out after processing %d/%d records", len(results), len(recordIDs))
		}
	}

	return results, nil
}
