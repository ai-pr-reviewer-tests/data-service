package middleware

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// CORSInterceptor adds CORS-like headers to gRPC responses.
type CORSInterceptor struct {
	allowedOrigins map[string]bool
}

// NewCORSInterceptor creates a new CORS interceptor.
func NewCORSInterceptor(origins []string) *CORSInterceptor {
	allowed := make(map[string]bool)
	for _, o := range origins {
		allowed[o] = true
	}
	return &CORSInterceptor{allowedOrigins: allowed}
}

// Unary returns a unary server interceptor for CORS.
func (c *CORSInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			origins := md.Get("origin")
			if len(origins) > 0 && c.allowedOrigins[origins[0]] {
				header := metadata.Pairs(
					"access-control-allow-origin", origins[0],
					"access-control-allow-methods", "POST, GET, OPTIONS",
				)
				grpc.SetHeader(ctx, header)
			}
		}
		return handler(ctx, req)
	}
}
