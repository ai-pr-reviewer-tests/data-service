package tracing

import (
	"context"
	"net/http"
	"time"
)

type TracedHTTPClient struct {
	client  *http.Client
	logger  *Logger
	service string
}

func NewTracedHTTPClient(logger *Logger, timeout time.Duration) *TracedHTTPClient {
	return &TracedHTTPClient{
		client: &http.Client{
			Timeout: timeout,
		},
		logger:  logger,
		service: logger.service,
	}
}

func (c *TracedHTTPClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	correlationID := GetCorrelationID(ctx)
	if correlationID != "" {
		req.Header.Set(CorrelationIDHeader, correlationID)
	}

	req.Header.Set("X-Origin-Service", c.service)

	start := time.Now()
	c.logger.Debug(ctx, "outgoing request", map[string]interface{}{
		"method": req.Method,
		"url":    req.URL.String(),
	})

	resp, err := c.client.Do(req.WithContext(ctx))
	duration := time.Since(start)

	if err != nil {
		c.logger.Error(ctx, "outgoing request failed", map[string]interface{}{
			"method":      req.Method,
			"url":         req.URL.String(),
			"duration_ms": duration.Milliseconds(),
			"error":       err.Error(),
		})
		return nil, err
	}

	c.logger.Info(ctx, "outgoing request completed", map[string]interface{}{
		"method":      req.Method,
		"url":         req.URL.String(),
		"status":      resp.StatusCode,
		"duration_ms": duration.Milliseconds(),
	})

	return resp, nil
}

func (c *TracedHTTPClient) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}
