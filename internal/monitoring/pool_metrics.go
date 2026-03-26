package monitoring

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type PoolMetrics struct {
	MaxOpenConnections int     `json:"max_open_connections"`
	OpenConnections    int     `json:"open_connections"`
	InUse              int     `json:"in_use"`
	Idle               int     `json:"idle"`
	WaitCount          int64   `json:"wait_count"`
	WaitDuration       string  `json:"wait_duration"`
	MaxIdleClosed      int64   `json:"max_idle_closed"`
	MaxLifetimeClosed  int64   `json:"max_lifetime_closed"`
	HealthCheckLatency string  `json:"health_check_latency"`
	Healthy            bool    `json:"healthy"`
	Utilization        float64 `json:"utilization_percent"`
}

type PoolMonitor struct {
	db         *sql.DB
	mu         sync.RWMutex
	latest     *PoolMetrics
	healthy    bool
	interval   time.Duration
	cancelFunc context.CancelFunc
}

func NewPoolMonitor(db *sql.DB, checkInterval time.Duration) *PoolMonitor {
	return &PoolMonitor{
		db:       db,
		healthy:  true,
		interval: checkInterval,
	}
}

func (pm *PoolMonitor) Start(ctx context.Context) {
	monitorCtx, cancel := context.WithCancel(ctx)
	pm.cancelFunc = cancel

	go pm.runHealthChecks(monitorCtx)
	go pm.collectMetrics(monitorCtx)
}

func (pm *PoolMonitor) Stop() {
	if pm.cancelFunc != nil {
		pm.cancelFunc()
	}
}

func (pm *PoolMonitor) runHealthChecks(ctx context.Context) {
	ticker := time.NewTicker(pm.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pm.performHealthCheck(ctx)
		}
	}
}

func (pm *PoolMonitor) performHealthCheck(ctx context.Context) {
	start := time.Now()

	err := pm.db.QueryRowContext(ctx, "SELECT 1").Err()
	latency := time.Since(start)

	pm.mu.Lock()
	defer pm.mu.Unlock()

	if err != nil {
		log.Printf("pool health check failed: %v (latency: %s)", err, latency)
		pm.healthy = false
	} else {
		pm.healthy = true
	}

	if pm.latest != nil {
		pm.latest.HealthCheckLatency = latency.String()
		pm.latest.Healthy = pm.healthy
	}
}

func (pm *PoolMonitor) collectMetrics(ctx context.Context) {
	ticker := time.NewTicker(pm.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pm.snapshotMetrics()
		}
	}
}

func (pm *PoolMonitor) snapshotMetrics() {
	stats := pm.db.Stats()

	utilization := 0.0
	if stats.MaxOpenConnections > 0 {
		utilization = float64(stats.InUse) / float64(stats.MaxOpenConnections) * 100
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.latest = &PoolMetrics{
		MaxOpenConnections: stats.MaxOpenConnections,
		OpenConnections:    stats.OpenConnections,
		InUse:              stats.InUse,
		Idle:               stats.Idle,
		WaitCount:          stats.WaitCount,
		WaitDuration:       stats.WaitDuration.String(),
		MaxIdleClosed:      stats.MaxIdleClosed,
		MaxLifetimeClosed:  stats.MaxLifetimeClosed,
		Healthy:            pm.healthy,
		Utilization:        utilization,
	}
}

func (pm *PoolMonitor) GetMetrics() *PoolMetrics {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if pm.latest == nil {
		return nil
	}

	metrics := *pm.latest
	return &metrics
}

func (pm *PoolMonitor) IsHealthy() bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.healthy
}

func (pm *PoolMonitor) CheckHealth(ctx context.Context) error {
	start := time.Now()
	err := pm.db.QueryRowContext(ctx, "SELECT 1").Err()
	latency := time.Since(start)

	pm.mu.Lock()
	defer pm.mu.Unlock()

	if err != nil {
		pm.healthy = false
		return err
	}

	pm.healthy = true
	if pm.latest != nil {
		pm.latest.HealthCheckLatency = latency.String()
		pm.latest.Healthy = true
	}

	return nil
}
