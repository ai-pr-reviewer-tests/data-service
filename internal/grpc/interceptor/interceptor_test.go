package interceptor

import (
	"testing"
	"time"
)

func TestNewAuthInterceptor(t *testing.T) {
	ai := NewAuthInterceptor("test-secret")
	if !ai.publicMethods["/dataservice.DataService/Health"] {
		t.Error("expected Health to be public")
	}
}

func TestNewRateLimiter(t *testing.T) {
	rl := NewRateLimiter(100, time.Minute)
	if rl.limit != 100 {
		t.Errorf("expected limit 100, got %d", rl.limit)
	}
}

func TestRateLimiterAllow(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)

	if !rl.allow("/test/Method") {
		t.Error("expected first request to be allowed")
	}
	if !rl.allow("/test/Method") {
		t.Error("expected second request to be allowed")
	}
	if rl.allow("/test/Method") {
		t.Error("expected third request to be denied")
	}
}

func TestNewMetrics(t *testing.T) {
	m := NewMetrics()
	total, errors, avg := m.GetStats("/test/Method")
	if total != 0 || errors != 0 || avg != 0 {
		t.Errorf("expected all zeros, got %d/%d/%v", total, errors, avg)
	}
}

func TestMetricsReset(t *testing.T) {
	m := NewMetrics()
	m.totalCalls["/test"] = 10
	m.Reset()

	total, _, _ := m.GetStats("/test")
	if total != 0 {
		t.Errorf("expected 0 after reset, got %d", total)
	}
}
