package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Validator defines the interface for request validation.
type Validator interface {
	Validate() error
}

// ValidationInterceptor validates incoming gRPC requests.
type ValidationInterceptor struct {
	skipMethods map[string]bool
}

// NewValidationInterceptor creates a new validation interceptor.
func NewValidationInterceptor() *ValidationInterceptor {
	return &ValidationInterceptor{
		skipMethods: map[string]bool{
			"/dataservice.DataService/Health": true,
		},
	}
}

// Unary returns a unary server interceptor for request validation.
func (v *ValidationInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if v.skipMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		if validator, ok := req.(Validator); ok {
			if err := validator.Validate(); err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
			}
		}

		return handler(ctx, req)
	}
}

// SanitizeString removes potentially dangerous characters from input.
func SanitizeString(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "<", "")
	s = strings.ReplaceAll(s, ">", "")
	s = strings.ReplaceAll(s, "'", "")
	s = strings.ReplaceAll(s, "\"", "")
	return s
}
