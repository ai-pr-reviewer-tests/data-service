package handler

import (
	"context"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	h := NewHealthHandler("1.0.0")
	result := h.Check(context.Background())
	if result["status"] != "serving" {
		t.Errorf("expected status serving, got %v", result["status"])
	}
	if result["version"] != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %v", result["version"])
	}
}
