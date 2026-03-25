package processor

import (
	"context"
	"testing"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

func TestValidateEmptyPayload(t *testing.T) {
	p := &Pipeline{}
	r := &model.Record{Source: "test"}
	if err := p.validate(context.Background(), r); err == nil {
		t.Error("expected error for empty payload")
	}
}

func TestValidateMissingSource(t *testing.T) {
	p := &Pipeline{}
	r := &model.Record{Payload: []byte("data")}
	if err := p.validate(context.Background(), r); err == nil {
		t.Error("expected error for missing source")
	}
}

func TestValidateSuccess(t *testing.T) {
	p := &Pipeline{}
	r := &model.Record{Source: "test", Payload: []byte("data")}
	if err := p.validate(context.Background(), r); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
