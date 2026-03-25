package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/ai-pr-reviewer-tests/data-service/internal/auth"
	"github.com/ai-pr-reviewer-tests/data-service/internal/cache"
	"github.com/ai-pr-reviewer-tests/data-service/internal/db"
	grpcserver "github.com/ai-pr-reviewer-tests/data-service/internal/grpc"
	"github.com/ai-pr-reviewer-tests/data-service/internal/grpc/health"
	"github.com/ai-pr-reviewer-tests/data-service/internal/handler"
	"github.com/ai-pr-reviewer-tests/data-service/internal/processor"
)

func main() {
	dsn := envOrDefault("DATABASE_URL", "postgres://localhost:5432/dataservice?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	jwtSecret := envOrDefault("JWT_SECRET", "change-me-in-production")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8080")
	grpcEnabled := envOrDefault("GRPC_ENABLED", "false")

	store, err := db.NewStore(dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer store.Close()

	redisCache := cache.New(redisAddr, "", 0, 5*time.Minute)
	if err := redisCache.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not available: %v", err)
	}

	pipe := processor.NewPipeline(store, 30*time.Second)
	h := handler.New(store, pipe)

	authMiddleware := auth.NewMiddleware(jwtSecret, nil)

	// Start gRPC server if enabled
	if grpcEnabled == "true" {
		cfg := grpcserver.DefaultConfig()
		grpcSrv, err := grpcserver.NewServer(cfg)
		if err != nil {
			log.Fatalf("failed to create gRPC server: %v", err)
		}

		healthChecker := health.NewChecker()
		healthChecker.Register("database", func(ctx context.Context) error {
			return nil // Would check DB connection
		})

		go func() {
			if err := grpcSrv.Start(); err != nil {
				log.Fatalf("gRPC server error: %v", err)
			}
		}()
		defer grpcSrv.Stop()
	}

	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods("GET")

	api := r.PathPrefix("/api").Subrouter()
	api.Use(authMiddleware.Authenticate)
	h.RegisterRoutes(api)

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("starting HTTP server on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("HTTP server forced shutdown: %v", err)
	}

	_ = redisCache
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
