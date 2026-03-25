package health

import (
	"context"
	"sync"
	"time"
)

// Status represents the health status of a service component.
type Status string

const (
	StatusServing    Status = "SERVING"
	StatusNotServing Status = "NOT_SERVING"
	StatusUnknown    Status = "UNKNOWN"
)

// Checker performs health checks on service dependencies.
type Checker struct {
	mu       sync.RWMutex
	checks   map[string]CheckFunc
	statuses map[string]Status
}

// CheckFunc is a function that returns an error if the component is unhealthy.
type CheckFunc func(ctx context.Context) error

// NewChecker creates a new health checker.
func NewChecker() *Checker {
	return &Checker{
		checks:   make(map[string]CheckFunc),
		statuses: make(map[string]Status),
	}
}

// Register adds a health check for a named component.
func (c *Checker) Register(name string, check CheckFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checks[name] = check
	c.statuses[name] = StatusUnknown
}

// Check runs all registered health checks.
func (c *Checker) Check(ctx context.Context) map[string]Status {
	c.mu.Lock()
	defer c.mu.Unlock()

	for name, check := range c.checks {
		checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if err := check(checkCtx); err != nil {
			c.statuses[name] = StatusNotServing
		} else {
			c.statuses[name] = StatusServing
		}
		cancel()
	}

	result := make(map[string]Status, len(c.statuses))
	for k, v := range c.statuses {
		result[k] = v
	}
	return result
}

// Overall returns the overall service health status.
func (c *Checker) Overall(ctx context.Context) Status {
	statuses := c.Check(ctx)
	for _, s := range statuses {
		if s != StatusServing {
			return StatusNotServing
		}
	}
	return StatusServing
}
