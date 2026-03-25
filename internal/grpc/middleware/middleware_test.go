package middleware

import (
	"testing"
	"time"
)

func TestNewTimeoutInterceptor(t *testing.T) {
	ti := NewTimeoutInterceptor(30 * time.Second)
	if ti.defaultTimeout != 30*time.Second {
		t.Errorf("expected 30s timeout, got %v", ti.defaultTimeout)
	}
}

func TestSetMethodTimeout(t *testing.T) {
	ti := NewTimeoutInterceptor(30 * time.Second)
	ti.SetMethodTimeout("/test/Method", 60*time.Second)

	if ti.methodTimeouts["/test/Method"] != 60*time.Second {
		t.Errorf("expected 60s timeout for method, got %v", ti.methodTimeouts["/test/Method"])
	}
}

func TestNewValidationInterceptor(t *testing.T) {
	vi := NewValidationInterceptor()
	if !vi.skipMethods["/dataservice.DataService/Health"] {
		t.Error("expected Health to be in skip methods")
	}
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"<script>alert('xss')</script>", "scriptalert(xss)/script"},
		{"  spaces  ", "spaces"},
		{"normal text", "normal text"},
	}

	for _, tt := range tests {
		result := SanitizeString(tt.input)
		if result != tt.expected {
			t.Errorf("SanitizeString(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestNewRetryInterceptor(t *testing.T) {
	ri := NewRetryInterceptor(3, 100*time.Millisecond, 5*time.Second)
	if ri.maxRetries != 3 {
		t.Errorf("expected 3 max retries, got %d", ri.maxRetries)
	}
	if ri.initialBackoff != 100*time.Millisecond {
		t.Errorf("expected 100ms initial backoff, got %v", ri.initialBackoff)
	}
}

func TestNewCompressionInterceptor(t *testing.T) {
	ci := NewCompressionInterceptor("gzip", 1024)
	if ci.algorithm != "gzip" {
		t.Errorf("expected gzip, got %s", ci.algorithm)
	}
	if ci.minSize != 1024 {
		t.Errorf("expected 1024, got %d", ci.minSize)
	}
}

func TestNewCORSInterceptor(t *testing.T) {
	ci := NewCORSInterceptor([]string{"http://localhost:3000", "https://app.example.com"})
	if !ci.allowedOrigins["http://localhost:3000"] {
		t.Error("expected localhost:3000 to be allowed")
	}
	if ci.allowedOrigins["http://evil.com"] {
		t.Error("expected evil.com to not be allowed")
	}
}
