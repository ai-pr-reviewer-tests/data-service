package server

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewServer(t *testing.T) {
	handler := http.NewServeMux()
	cfg := DefaultConfig(handler)
	srv := New(cfg)

	if srv == nil {
		t.Fatal("expected non-nil server")
	}
	if srv.httpServer == nil {
		t.Fatal("expected non-nil HTTP server")
	}
	if srv.InFlightRequests() != 0 {
		t.Errorf("expected 0 in-flight requests, got %d", srv.InFlightRequests())
	}
}

func TestDefaultConfig(t *testing.T) {
	handler := http.NewServeMux()
	cfg := DefaultConfig(handler)

	if cfg.Addr != ":8080" {
		t.Errorf("expected addr :8080, got %s", cfg.Addr)
	}
	if cfg.ShutdownTimeout != 30*time.Second {
		t.Errorf("expected 30s shutdown timeout, got %v", cfg.ShutdownTimeout)
	}
	if cfg.DrainTimeout != 10*time.Second {
		t.Errorf("expected 10s drain timeout, got %v", cfg.DrainTimeout)
	}
}

func TestRequestTracking(t *testing.T) {
	requestStarted := make(chan struct{})
	requestContinue := make(chan struct{})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-requestContinue
		w.WriteHeader(http.StatusOK)
	})

	cfg := DefaultConfig(handler)
	srv := New(cfg)

	go func() {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()
		srv.httpServer.Handler.ServeHTTP(rec, req)
	}()

	<-requestStarted

	if count := srv.InFlightRequests(); count != 1 {
		t.Errorf("expected 1 in-flight request, got %d", count)
	}

	close(requestContinue)
	time.Sleep(10 * time.Millisecond)

	if count := srv.InFlightRequests(); count != 0 {
		t.Errorf("expected 0 in-flight requests after completion, got %d", count)
	}
}

func TestRejectDuringShutdown(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cfg := DefaultConfig(handler)
	srv := New(cfg)

	// Simulate shutdown state
	atomic.StoreInt32(&srv.shuttingDown, 1)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 during shutdown, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("expected Retry-After header during shutdown")
	}
}

func TestIsShuttingDown(t *testing.T) {
	handler := http.NewServeMux()
	cfg := DefaultConfig(handler)
	srv := New(cfg)

	if srv.IsShuttingDown() {
		t.Error("expected server to not be shutting down initially")
	}

	atomic.StoreInt32(&srv.shuttingDown, 1)
	if !srv.IsShuttingDown() {
		t.Error("expected server to be shutting down after flag set")
	}
}

func TestConcurrentRequests(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	cfg := DefaultConfig(handler)
	srv := New(cfg)

	var wg sync.WaitGroup
	numRequests := 10

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rec := httptest.NewRecorder()
			srv.httpServer.Handler.ServeHTTP(rec, req)
		}()
	}

	// Give goroutines time to start
	time.Sleep(2 * time.Millisecond)

	inFlight := srv.InFlightRequests()
	if inFlight == 0 {
		t.Error("expected some in-flight requests during concurrent test")
	}

	wg.Wait()

	if count := srv.InFlightRequests(); count != 0 {
		t.Errorf("expected 0 in-flight requests after all complete, got %d", count)
	}
}

func TestShutdownCallbacks(t *testing.T) {
	startCalled := false
	completeCalled := false

	handler := http.NewServeMux()
	cfg := DefaultConfig(handler)
	cfg.OnShutdownStart = func() { startCalled = true }
	cfg.OnShutdownComplete = func() { completeCalled = true }

	srv := New(cfg)

	err := srv.Shutdown()
	if err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}

	if !startCalled {
		t.Error("expected OnShutdownStart to be called")
	}
	if !completeCalled {
		t.Error("expected OnShutdownComplete to be called")
	}
}
