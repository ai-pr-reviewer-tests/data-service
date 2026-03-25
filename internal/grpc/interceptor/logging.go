package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor provides request logging for gRPC calls.
type LoggingInterceptor struct{}

// NewLoggingInterceptor creates a new logging interceptor.
func NewLoggingInterceptor() *LoggingInterceptor {
	return &LoggingInterceptor{}
}

// Unary returns a unary server interceptor for logging.
func (l *LoggingInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		st, _ := status.FromError(err)
		log.Printf("gRPC unary call: method=%s duration=%v status=%s",
			info.FullMethod, duration, st.Code())

		return resp, err
	}
}

// Stream returns a stream server interceptor for logging.
func (l *LoggingInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		err := handler(srv, ss)
		duration := time.Since(start)

		st, _ := status.FromError(err)
		log.Printf("gRPC stream call: method=%s duration=%v status=%s",
			info.FullMethod, duration, st.Code())

		return err
	}
}
