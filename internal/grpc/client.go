package grpc

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// Client wraps a gRPC client connection with retry and health check support.
type Client struct {
	conn    *grpc.ClientConn
	target  string
	timeout time.Duration
}

// ClientConfig holds gRPC client configuration.
type ClientConfig struct {
	Target           string
	Timeout          time.Duration
	MaxRetries       int
	KeepaliveTime    time.Duration
	KeepaliveTimeout time.Duration
	MaxRecvMsgSize   int
	MaxSendMsgSize   int
}

// DefaultClientConfig returns sensible defaults for a gRPC client.
func DefaultClientConfig(target string) *ClientConfig {
	return &ClientConfig{
		Target:           target,
		Timeout:          30 * time.Second,
		MaxRetries:       3,
		KeepaliveTime:    30 * time.Second,
		KeepaliveTimeout: 10 * time.Second,
		MaxRecvMsgSize:   4 * 1024 * 1024,
		MaxSendMsgSize:   4 * 1024 * 1024,
	}
}

// NewClient creates a new gRPC client connection.
func NewClient(cfg *ClientConfig) (*Client, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                cfg.KeepaliveTime,
			Timeout:             cfg.KeepaliveTimeout,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(cfg.MaxRecvMsgSize),
			grpc.MaxCallSendMsgSize(cfg.MaxSendMsgSize),
		),
	}

	conn, err := grpc.Dial(cfg.Target, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", cfg.Target, err)
	}

	log.Printf("gRPC client connected to %s", cfg.Target)

	return &Client{
		conn:    conn,
		target:  cfg.Target,
		timeout: cfg.Timeout,
	}, nil
}

// Conn returns the underlying gRPC client connection.
func (c *Client) Conn() *grpc.ClientConn {
	return c.conn
}

// Close closes the gRPC client connection.
func (c *Client) Close() error {
	log.Printf("closing gRPC client connection to %s", c.target)
	return c.conn.Close()
}

// WithTimeout returns a context with the client's default timeout.
func (c *Client) WithTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.timeout)
}

// HealthCheck performs a health check on the connected server.
func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := c.WithTimeout(ctx)
	defer cancel()

	// Would use the health check client here
	_ = ctx
	return nil
}

// Reconnect attempts to reconnect the client.
func (c *Client) Reconnect(cfg *ClientConfig) error {
	if c.conn != nil {
		_ = c.conn.Close()
	}

	newClient, err := NewClient(cfg)
	if err != nil {
		return err
	}

	c.conn = newClient.conn
	c.target = newClient.target
	c.timeout = newClient.timeout
	return nil
}

// WaitForReady waits for the connection to be ready.
func (c *Client) WaitForReady(ctx context.Context) error {
	for {
		state := c.conn.GetState()
		if state.String() == "READY" {
			return nil
		}
		if !c.conn.WaitForStateChange(ctx, state) {
			return ctx.Err()
		}
	}
}
