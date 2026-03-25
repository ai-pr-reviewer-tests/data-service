package interceptor

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// Metrics tracks gRPC call statistics.
type Metrics struct {
	mu          sync.RWMutex
	totalCalls  map[string]int64
	errorCalls  map[string]int64
	durations   map[string][]time.Duration
}

// NewMetrics creates a new metrics collector.
func NewMetrics() *Metrics {
	return &Metrics{
		totalCalls: make(map[string]int64),
		errorCalls: make(map[string]int64),
		durations:  make(map[string][]time.Duration),
	}
}

// Unary returns a unary server interceptor for metrics collection.
func (m *Metrics) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		m.mu.Lock()
		defer m.mu.Unlock()

		m.totalCalls[info.FullMethod]++
		m.durations[info.FullMethod] = append(m.durations[info.FullMethod], duration)

		if err != nil {
			m.errorCalls[info.FullMethod]++
		}

		return resp, err
	}
}

// GetStats returns current metrics for a method.
func (m *Metrics) GetStats(method string) (total, errors int64, avgDuration time.Duration) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total = m.totalCalls[method]
	errors = m.errorCalls[method]

	durations := m.durations[method]
	if len(durations) > 0 {
		var sum time.Duration
		for _, d := range durations {
			sum += d
		}
		avgDuration = sum / time.Duration(len(durations))
	}
	return
}

// MethodStats returns stats for all methods.
func (m *Metrics) MethodStats() map[string]map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]map[string]interface{})
	for method := range m.totalCalls {
		total, errors, avg := m.GetStats(method)
		stats[method] = map[string]interface{}{
			"total_calls":  total,
			"error_calls":  errors,
			"avg_duration": avg.String(),
		}
	}
	return stats
}

// Reset clears all collected metrics.
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.totalCalls = make(map[string]int64)
	m.errorCalls = make(map[string]int64)
	m.durations = make(map[string][]time.Duration)
}

// Ignore for now - needed for proto status
var _ = status.Code
