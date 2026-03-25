package grpc

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

// Server wraps the gRPC server with configuration and lifecycle management.
type Server struct {
	grpcServer *grpc.Server
	listener   net.Listener
	port       int
	startTime  time.Time
}

// Config holds gRPC server configuration.
type Config struct {
	Port              int
	MaxRecvMsgSize    int
	MaxSendMsgSize    int
	MaxConcurrentStreams uint32
	KeepaliveTime     time.Duration
	KeepaliveTimeout  time.Duration
}

// DefaultConfig returns sensible defaults for the gRPC server.
func DefaultConfig() *Config {
	return &Config{
		Port:              9090,
		MaxRecvMsgSize:    4 * 1024 * 1024,
		MaxSendMsgSize:    4 * 1024 * 1024,
		MaxConcurrentStreams: 100,
		KeepaliveTime:     30 * time.Second,
		KeepaliveTimeout:  10 * time.Second,
	}
}

// NewServer creates a new gRPC server with the given configuration.
func NewServer(cfg *Config) (*Server, error) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %d: %w", cfg.Port, err)
	}

	opts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(cfg.MaxSendMsgSize),
		grpc.MaxConcurrentStreams(cfg.MaxConcurrentStreams),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    cfg.KeepaliveTime,
			Timeout: cfg.KeepaliveTimeout,
		}),
	}

	s := grpc.NewServer(opts...)
	reflection.Register(s)

	return &Server{
		grpcServer: s,
		listener:   lis,
		port:       cfg.Port,
		startTime:  time.Now(),
	}, nil
}

// Start begins serving gRPC requests.
func (s *Server) Start() error {
	log.Printf("gRPC server starting on port %d", s.port)
	return s.grpcServer.Serve(s.listener)
}

// Stop gracefully stops the gRPC server.
func (s *Server) Stop() {
	log.Println("gRPC server stopping...")
	s.grpcServer.GracefulStop()
}

// Uptime returns the duration since the server started.
func (s *Server) Uptime() time.Duration {
	return time.Since(s.startTime)
}

// GRPCServer returns the underlying grpc.Server for service registration.
func (s *Server) GRPCServer() *grpc.Server {
	return s.grpcServer
}

// RunWithContext starts the server and stops it when the context is cancelled.
func (s *Server) RunWithContext(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	select {
	case <-ctx.Done():
		s.Stop()
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
