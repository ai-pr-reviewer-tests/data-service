package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// TracingInterceptor adds trace IDs to gRPC requests.
type TracingInterceptor struct{}

// NewTracingInterceptor creates a new tracing interceptor.
func NewTracingInterceptor() *TracingInterceptor {
	return &TracingInterceptor{}
}

// Unary returns a unary server interceptor for tracing.
func (t *TracingInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		traceID := extractOrGenerateTraceID(ctx)
		log.Printf("trace=%s method=%s", traceID, info.FullMethod)

		header := metadata.Pairs("x-trace-id", traceID)
		grpc.SetHeader(ctx, header)

		return handler(ctx, req)
	}
}

func extractOrGenerateTraceID(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		traceIDs := md.Get("x-trace-id")
		if len(traceIDs) > 0 {
			return traceIDs[0]
		}
	}

	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
