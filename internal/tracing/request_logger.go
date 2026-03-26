package tracing

import (
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.written += int64(n)
	return n, err
}

func RequestLoggerMiddleware(logger *Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := newStatusRecorder(w)

			next.ServeHTTP(recorder, r)

			duration := time.Since(start)

			logger.Info(r.Context(), "request completed", map[string]interface{}{
				"method":         r.Method,
				"path":           r.URL.Path,
				"status":         recorder.statusCode,
				"duration_ms":    duration.Milliseconds(),
				"bytes_written":  recorder.written,
				"user_agent":     r.UserAgent(),
				"remote_addr":    r.RemoteAddr,
				"content_length": r.ContentLength,
			})
		})
	}
}
