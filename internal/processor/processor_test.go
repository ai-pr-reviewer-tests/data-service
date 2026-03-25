package processor

import (
	"testing"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

func TestValidateEmptyPayload(t *testing.T) {
	p := &Pipeline{}
	r := &model.Record{Source: "test"}
	if err := p.validate(r); err == nil {
		t.Error("expected error for empty payload")
	}
}

func TestValidateSuccess(t *testing.T) {
	p := &Pipeline{}
	r := &model.Record{Source: "test", Payload: []byte("data")}
	if err := p.validate(r); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
