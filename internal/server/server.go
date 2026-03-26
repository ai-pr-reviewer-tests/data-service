package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Config holds server configuration options.
type Config struct {
	Addr              string
	Handler           http.Handler
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	DrainTimeout      time.Duration
	OnShutdownStart   func()
	OnShutdownComplete func()
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig(handler http.Handler) Config {
	return Config{
		Addr:            ":8080",
		Handler:         handler,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    15 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 30 * time.Second,
		DrainTimeout:    10 * time.Second,
	}
}

// Server wraps an HTTP server with graceful shutdown capabilities.
// It tracks in-flight requests and ensures they complete before
// the server fully stops.
type Server struct {
	httpServer      *http.Server
	config          Config
	inFlightCount   int64
	shuttingDown    int32
	shutdownOnce    sync.Once
	requestsDrained chan struct{}
}

// New creates a new Server with the given configuration.
func New(cfg Config) *Server {
	s := &Server{
		config:          cfg,
		requestsDrained: make(chan struct{}),
	}

	// Wrap the handler with request tracking middleware
	trackedHandler := s.requestTrackingMiddleware(cfg.Handler)

	s.httpServer = &http.Server{
		Addr:         cfg.Addr,
		Handler:      trackedHandler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return s
}

// requestTrackingMiddleware wraps the handler to track in-flight requests.
func (s *Server) requestTrackingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Reject new requests if we're shutting down
		if atomic.LoadInt32(&s.shuttingDown) == 1 {
			w.Header().Set("Connection", "close")
			w.Header().Set("Retry-After", "30")
			http.Error(w, "server is shutting down", http.StatusServiceUnavailable)
			return
		}

		atomic.AddInt64(&s.inFlightCount, 1)
		defer func() {
			count := atomic.AddInt64(&s.inFlightCount, -1)
			if count == 0 && atomic.LoadInt32(&s.shuttingDown) == 1 {
				s.shutdownOnce.Do(func() {
					close(s.requestsDrained)
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// InFlightRequests returns the number of currently in-flight requests.
func (s *Server) InFlightRequests() int64 {
	return atomic.LoadInt64(&s.inFlightCount)
}

// ListenAndServe starts the HTTP server and blocks until a shutdown
// signal is received. It then performs a graceful shutdown.
func (s *Server) ListenAndServe() error {
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("server: listening on %s", s.config.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("server listen error: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case sig := <-quit:
		log.Printf("server: received signal %v, initiating shutdown", sig)
	}

	return s.Shutdown()
}

// Shutdown performs a graceful shutdown of the server.
//
// The shutdown sequence:
// 1. Mark the server as shutting down (reject new requests)
// 2. Notify listeners that shutdown has started
// 3. Close the database connection pool to free resources
// 4. Wait for in-flight requests to drain (with timeout)
// 5. Shut down the HTTP server
// 6. Notify listeners that shutdown is complete
func (s *Server) Shutdown() error {
	atomic.StoreInt32(&s.shuttingDown, 1)
	log.Println("server: shutdown initiated, rejecting new requests")

	if s.config.OnShutdownStart != nil {
		s.config.OnShutdownStart()
	}

	// Create a deadline context for the entire shutdown process
	ctx, cancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
	defer cancel()

	// Close dependent resources first to free up connections
	if closer, ok := s.config.Handler.(interface{ CloseResources() }); ok {
		log.Println("server: closing dependent resources")
		closer.CloseResources()
	}

	// Wait for in-flight requests to complete
	if inflight := atomic.LoadInt64(&s.inFlightCount); inflight > 0 {
		log.Printf("server: waiting for %d in-flight requests to drain", inflight)

		drainCtx, drainCancel := context.WithTimeout(ctx, s.config.DrainTimeout)
		defer drainCancel()

		select {
		case <-s.requestsDrained:
			log.Println("server: all in-flight requests drained successfully")
		case <-drainCtx.Done():
			remaining := atomic.LoadInt64(&s.inFlightCount)
			log.Printf("server: drain timeout reached, %d requests still in flight", remaining)
		}
	} else {
		log.Println("server: no in-flight requests, proceeding with shutdown")
	}

	// Shut down the HTTP server (stops accepting new connections)
	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Printf("server: HTTP shutdown error: %v", err)
		return fmt.Errorf("HTTP server shutdown: %w", err)
	}

	if s.config.OnShutdownComplete != nil {
		s.config.OnShutdownComplete()
	}

	log.Println("server: shutdown complete")
	return nil
}

// IsShuttingDown returns true if the server is in the process of shutting down.
func (s *Server) IsShuttingDown() bool {
	return atomic.LoadInt32(&s.shuttingDown) == 1
}
