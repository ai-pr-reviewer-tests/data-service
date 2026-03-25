package grpc

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.MaxConcurrentStreams != 100 {
		t.Errorf("expected 100 max streams, got %d", cfg.MaxConcurrentStreams)
	}
}
