package monitoring

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status    string       `json:"status"`
	Timestamp string       `json:"timestamp"`
	Checks    HealthChecks `json:"checks"`
}

type HealthChecks struct {
	Database DatabaseHealth `json:"database"`
}

type DatabaseHealth struct {
	Status  string       `json:"status"`
	Latency string       `json:"latency,omitempty"`
	Pool    *PoolMetrics `json:"pool,omitempty"`
}

type MetricsHandler struct {
	poolMonitor      *PoolMonitor
	healthTimeout    time.Duration
}

func NewMetricsHandler(pm *PoolMonitor) *MetricsHandler {
	return &MetricsHandler{
		poolMonitor:   pm,
		healthTimeout: 5 * time.Second,
	}
}

func (h *MetricsHandler) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := h.poolMonitor.GetMetrics()
	if metrics == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "metrics not yet available",
		})
		return
	}

	writeJSON(w, http.StatusOK, metrics)
}

func (h *MetricsHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.healthTimeout)
	defer cancel()

	err := h.poolMonitor.CheckHealth(ctx)

	response := HealthResponse{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks: HealthChecks{
			Database: DatabaseHealth{
				Pool: h.poolMonitor.GetMetrics(),
			},
		},
	}

	if err != nil {
		response.Status = "unhealthy"
		response.Checks.Database.Status = "unhealthy"
		writeJSON(w, http.StatusServiceUnavailable, response)
		return
	}

	response.Status = "healthy"
	response.Checks.Database.Status = "healthy"
	writeJSON(w, http.StatusOK, response)
}

func (h *MetricsHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/metrics/pool", h.HandleMetrics)
	mux.HandleFunc("/health", h.HandleHealth)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
