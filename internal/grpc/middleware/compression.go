package middleware

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// CompressionInterceptor manages gRPC response compression.
type CompressionInterceptor struct {
	algorithm string
	minSize   int
}

// NewCompressionInterceptor creates a new compression interceptor.
func NewCompressionInterceptor(algorithm string, minSize int) *CompressionInterceptor {
	return &CompressionInterceptor{
		algorithm: algorithm,
		minSize:   minSize,
	}
}

// Unary returns a unary server interceptor for compression.
func (c *CompressionInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			encodings := md.Get("grpc-accept-encoding")
			for _, enc := range encodings {
				if enc == c.algorithm {
					log.Printf("client supports %s compression for %s", c.algorithm, info.FullMethod)
				}
			}
		}

		resp, err := handler(ctx, req)
		return resp, err
	}
}
