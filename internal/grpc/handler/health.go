package handler

import (
	"context"
	"time"
)

// HealthHandler handles gRPC health check requests.
type HealthHandler struct {
	version   string
	startTime time.Time
}

// NewHealthHandler creates a new health check handler.
func NewHealthHandler(version string) *HealthHandler {
	return &HealthHandler{
		version:   version,
		startTime: time.Now(),
	}
}

// Check returns the current health status.
func (h *HealthHandler) Check(ctx context.Context) map[string]interface{} {
	return map[string]interface{}{
		"status":         "serving",
		"version":        h.version,
		"uptime_seconds": int64(time.Since(h.startTime).Seconds()),
	}
}
