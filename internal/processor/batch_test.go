package processor

import (
	"context"
	"testing"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type mockStore struct{}

func (m *mockStore) GetRecord(ctx context.Context, id string) (*model.Record, error) {
	return &model.Record{
		ID:      id,
		Source:  "test",
		Payload: []byte("test data"),
	}, nil
}

func (m *mockStore) UpdateStatus(ctx context.Context, id, status string) error {
	return nil
}

func TestExecuteBatchEmpty(t *testing.T) {
	p := NewPipeline(&mockStore{}, 30)
	resp, err := p.ExecuteBatch(context.Background(), &model.BatchRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalCount != 0 {
		t.Errorf("expected 0 total, got %d", resp.TotalCount)
	}
}
