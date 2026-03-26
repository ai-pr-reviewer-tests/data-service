package monitoring

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPoolMetricsSerialization(t *testing.T) {
	metrics := &PoolMetrics{
		MaxOpenConnections: 25,
		OpenConnections:    10,
		InUse:              8,
		Idle:               2,
		WaitCount:          100,
		WaitDuration:       "5.2s",
		MaxIdleClosed:      50,
		MaxLifetimeClosed:  20,
		HealthCheckLatency: "1.5ms",
		Healthy:            true,
		Utilization:        32.0,
	}

	data, err := json.Marshal(metrics)
	if err != nil {
		t.Fatalf("failed to marshal metrics: %v", err)
	}

	var decoded PoolMetrics
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal metrics: %v", err)
	}

	if decoded.MaxOpenConnections != 25 {
		t.Errorf("expected MaxOpenConnections 25, got %d", decoded.MaxOpenConnections)
	}
	if decoded.InUse != 8 {
		t.Errorf("expected InUse 8, got %d", decoded.InUse)
	}
	if decoded.Utilization != 32.0 {
		t.Errorf("expected Utilization 32.0, got %f", decoded.Utilization)
	}
	if !decoded.Healthy {
		t.Error("expected Healthy true")
	}
}

func TestUtilizationCalculation(t *testing.T) {
	tests := []struct {
		name     string
		inUse    int
		maxOpen  int
		expected float64
	}{
		{"zero max", 0, 0, 0.0},
		{"no usage", 0, 25, 0.0},
		{"partial usage", 10, 25, 40.0},
		{"full usage", 25, 25, 100.0},
		{"half usage", 5, 10, 50.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			utilization := 0.0
			if tc.maxOpen > 0 {
				utilization = float64(tc.inUse) / float64(tc.maxOpen) * 100
			}

			if utilization != tc.expected {
				t.Errorf("expected utilization %.1f%%, got %.1f%%", tc.expected, utilization)
			}
		})
	}
}

func TestHealthResponseFormat(t *testing.T) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: "2025-01-15T10:30:00Z",
		Checks: HealthChecks{
			Database: DatabaseHealth{
				Status:  "healthy",
				Latency: "1ms",
				Pool: &PoolMetrics{
					MaxOpenConnections: 25,
					OpenConnections:    5,
					InUse:              3,
					Idle:               2,
					Healthy:            true,
					Utilization:        12.0,
				},
			},
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded HealthResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Status != "healthy" {
		t.Errorf("expected status healthy, got %s", decoded.Status)
	}
	if decoded.Checks.Database.Status != "healthy" {
		t.Errorf("expected db status healthy, got %s", decoded.Checks.Database.Status)
	}
	if decoded.Checks.Database.Pool.InUse != 3 {
		t.Errorf("expected pool InUse 3, got %d", decoded.Checks.Database.Pool.InUse)
	}
}

func TestMetricsEndpointNoData(t *testing.T) {
	pm := &PoolMonitor{healthy: true}
	handler := NewMetricsHandler(pm)

	req := httptest.NewRequest("GET", "/metrics/pool", nil)
	rec := httptest.NewRecorder()
	handler.HandleMetrics(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestMetricsEndpointWithData(t *testing.T) {
	pm := &PoolMonitor{
		healthy: true,
		latest: &PoolMetrics{
			MaxOpenConnections: 25,
			OpenConnections:    10,
			InUse:              5,
			Idle:               5,
			Healthy:            true,
			Utilization:        20.0,
		},
	}
	handler := NewMetricsHandler(pm)

	req := httptest.NewRequest("GET", "/metrics/pool", nil)
	rec := httptest.NewRecorder()
	handler.HandleMetrics(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var metrics PoolMetrics
	if err := json.NewDecoder(rec.Body).Decode(&metrics); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if metrics.InUse != 5 {
		t.Errorf("expected InUse 5, got %d", metrics.InUse)
	}
}

func TestIsHealthy(t *testing.T) {
	pm := &PoolMonitor{healthy: true}
	if !pm.IsHealthy() {
		t.Error("expected healthy")
	}

	pm.healthy = false
	if pm.IsHealthy() {
		t.Error("expected unhealthy")
	}
}

func TestGetMetricsReturnsSnapshot(t *testing.T) {
	pm := &PoolMonitor{
		healthy: true,
		latest: &PoolMetrics{
			InUse: 5,
		},
	}

	m1 := pm.GetMetrics()
	m1.InUse = 99

	m2 := pm.GetMetrics()
	if m2.InUse != 5 {
		t.Errorf("GetMetrics should return a copy, got InUse=%d", m2.InUse)
	}
}
