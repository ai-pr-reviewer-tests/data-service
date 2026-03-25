package handler

import (
	"testing"
	"time"
)

func TestNewProcessingHandler(t *testing.T) {
	h := NewProcessingHandler(nil, 30*time.Second)
	if h.timeout != 30*time.Second {
		t.Errorf("expected 30s timeout, got %v", h.timeout)
	}
}
