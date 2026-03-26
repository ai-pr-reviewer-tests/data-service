package tracing

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewareGeneratesCorrelationID(t *testing.T) {
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := GetCorrelationID(r.Context())
		if id == "" {
			t.Error("expected non-empty correlation ID in context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get(CorrelationIDHeader) == "" {
		t.Error("expected correlation ID in response header")
	}
}

func TestMiddlewarePreservesIncomingCorrelationID(t *testing.T) {
	expectedID := "test-correlation-id-123"

	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := GetCorrelationID(r.Context())
		if id != expectedID {
			t.Errorf("expected correlation ID %q, got %q", expectedID, id)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(CorrelationIDHeader, expectedID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get(CorrelationIDHeader) != expectedID {
		t.Errorf("expected response header %q, got %q", expectedID, rec.Header().Get(CorrelationIDHeader))
	}
}

func TestGetCorrelationIDEmptyContext(t *testing.T) {
	id := GetCorrelationID(context.Background())
	if id != "" {
		t.Errorf("expected empty string, got %q", id)
	}
}

func TestSetCorrelationID(t *testing.T) {
	ctx := SetCorrelationID(context.Background(), "manual-id")
	id := GetCorrelationID(ctx)
	if id != "manual-id" {
		t.Errorf("expected %q, got %q", "manual-id", id)
	}
}

func TestLoggerOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger("test-service", &buf, LevelInfo)

	ctx := SetCorrelationID(context.Background(), "log-test-id")
	logger.Info(ctx, "test message", map[string]interface{}{
		"key": "value",
	})

	var entry LogEntry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log output: %v", err)
	}

	if entry.Level != LevelInfo {
		t.Errorf("expected level %q, got %q", LevelInfo, entry.Level)
	}
	if entry.Message != "test message" {
		t.Errorf("expected message %q, got %q", "test message", entry.Message)
	}
	if entry.CorrelationID != "log-test-id" {
		t.Errorf("expected correlation ID %q, got %q", "log-test-id", entry.CorrelationID)
	}
	if entry.Service != "test-service" {
		t.Errorf("expected service %q, got %q", "test-service", entry.Service)
	}
	if entry.Fields["key"] != "value" {
		t.Errorf("expected field key=value, got %v", entry.Fields["key"])
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger("test-service", &buf, LevelWarn)

	ctx := context.Background()
	logger.Debug(ctx, "debug message", nil)
	logger.Info(ctx, "info message", nil)

	if buf.Len() > 0 {
		t.Error("expected no output for messages below warn level")
	}

	logger.Warn(ctx, "warn message", nil)
	if buf.Len() == 0 {
		t.Error("expected output for warn level message")
	}
}

func TestRequestLoggerMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger("test-service", &buf, LevelInfo)

	handler := RequestLoggerMiddleware(logger)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("hello"))
		}),
	)

	req := httptest.NewRequest("GET", "/api/test", nil)
	ctx := SetCorrelationID(req.Context(), "req-log-test")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var entry LogEntry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if entry.CorrelationID != "req-log-test" {
		t.Errorf("expected correlation ID %q, got %q", "req-log-test", entry.CorrelationID)
	}

	if entry.Fields["method"] != "GET" {
		t.Errorf("expected method GET, got %v", entry.Fields["method"])
	}
	if entry.Fields["path"] != "/api/test" {
		t.Errorf("expected path /api/test, got %v", entry.Fields["path"])
	}

	status, ok := entry.Fields["status"].(float64)
	if !ok || int(status) != 200 {
		t.Errorf("expected status 200, got %v", entry.Fields["status"])
	}
}

func TestStatusRecorderDefaults(t *testing.T) {
	rec := httptest.NewRecorder()
	sr := newStatusRecorder(rec)

	if sr.statusCode != http.StatusOK {
		t.Errorf("expected default status %d, got %d", http.StatusOK, sr.statusCode)
	}

	sr.WriteHeader(http.StatusNotFound)
	if sr.statusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, sr.statusCode)
	}
}
