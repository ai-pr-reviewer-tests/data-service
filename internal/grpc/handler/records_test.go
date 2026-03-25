package handler

import (
	"testing"
	"time"
)

func TestNewRecordHandler(t *testing.T) {
	h := NewRecordHandler(nil, 30*time.Second)
	if h.timeout != 30*time.Second {
		t.Errorf("expected 30s timeout, got %v", h.timeout)
	}
}
