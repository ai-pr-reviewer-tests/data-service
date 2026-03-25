package middleware

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RetryInterceptor retries failed gRPC calls with exponential backoff.
type RetryInterceptor struct {
	maxRetries     int
	initialBackoff time.Duration
	maxBackoff     time.Duration
	retryableCodes map[codes.Code]bool
}

// NewRetryInterceptor creates a retry interceptor.
func NewRetryInterceptor(maxRetries int, initialBackoff, maxBackoff time.Duration) *RetryInterceptor {
	return &RetryInterceptor{
		maxRetries:     maxRetries,
		initialBackoff: initialBackoff,
		maxBackoff:     maxBackoff,
		retryableCodes: map[codes.Code]bool{
			codes.Unavailable:     true,
			codes.DeadlineExceeded: true,
			codes.ResourceExhausted: true,
		},
	}
}

// Unary returns a unary server interceptor for retry logic.
// Note: This is typically a client-side interceptor, but included here for completeness.
func (r *RetryInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		var lastErr error
		backoff := r.initialBackoff

		for attempt := 0; attempt <= r.maxRetries; attempt++ {
			resp, err := handler(ctx, req)
			if err == nil {
				return resp, nil
			}

			st, ok := status.FromError(err)
			if !ok || !r.retryableCodes[st.Code()] {
				return nil, err
			}

			lastErr = err
			if attempt < r.maxRetries {
				log.Printf("retrying %s (attempt %d/%d) after %v: %v",
					info.FullMethod, attempt+1, r.maxRetries, backoff, err)

				select {
				case <-time.After(backoff):
				case <-ctx.Done():
					return nil, ctx.Err()
				}

				backoff *= 2
				if backoff > r.maxBackoff {
					backoff = r.maxBackoff
				}
			}
		}

		return nil, lastErr
	}
}
