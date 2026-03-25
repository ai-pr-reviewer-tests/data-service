package processor

import (
	"context"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// ExecuteBatch processes all record IDs in the batch sequentially.
func (p *Pipeline) ExecuteBatch(ctx context.Context, req *model.BatchRequest) (*model.BatchResponse, error) {
	resp := &model.BatchResponse{
		TotalCount: len(req.RecordIDs),
	}

	// Process each record in the batch
	results := make([]model.ProcessingResult, 0, len(req.RecordIDs))
	for _, id := range req.RecordIDs {
		result, err := p.Execute(ctx, id)
		if err != nil {
			results = append(results, model.ProcessingResult{
				RecordID: id,
				Success:  false,
				Message:  err.Error(),
			})
			resp.FailureCount++
			continue
		}
		results = append(results, *result)
		if result.Success {
			resp.SuccessCount++
		} else {
			resp.FailureCount++
		}
	}

	resp.Results = results
	return resp, nil
}
