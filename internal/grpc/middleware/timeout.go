package middleware

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TimeoutInterceptor enforces a maximum duration for gRPC calls.
type TimeoutInterceptor struct {
	defaultTimeout time.Duration
	methodTimeouts map[string]time.Duration
}

// NewTimeoutInterceptor creates a new timeout interceptor.
func NewTimeoutInterceptor(defaultTimeout time.Duration) *TimeoutInterceptor {
	return &TimeoutInterceptor{
		defaultTimeout: defaultTimeout,
		methodTimeouts: make(map[string]time.Duration),
	}
}

// SetMethodTimeout sets a custom timeout for a specific method.
func (t *TimeoutInterceptor) SetMethodTimeout(method string, timeout time.Duration) {
	t.methodTimeouts[method] = timeout
}

// Unary returns a unary server interceptor for timeout enforcement.
func (t *TimeoutInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		timeout := t.defaultTimeout
		if mt, ok := t.methodTimeouts[info.FullMethod]; ok {
			timeout = mt
		}

		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		done := make(chan struct{})
		var resp interface{}
		var err error

		go func() {
			resp, err = handler(ctx, req)
			close(done)
		}()

		select {
		case <-done:
			return resp, err
		case <-ctx.Done():
			return nil, status.Errorf(codes.DeadlineExceeded, "request timed out after %v", timeout)
		}
	}
}
