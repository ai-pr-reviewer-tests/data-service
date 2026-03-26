package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/gorilla/mux"

	"github.com/ai-pr-reviewer-tests/data-service/internal/auth"
	"github.com/ai-pr-reviewer-tests/data-service/internal/cache"
	"github.com/ai-pr-reviewer-tests/data-service/internal/db"
	"github.com/ai-pr-reviewer-tests/data-service/internal/handler"
	"github.com/ai-pr-reviewer-tests/data-service/internal/processor"
	"github.com/ai-pr-reviewer-tests/data-service/internal/server"
)

func main() {
	dsn := envOrDefault("DATABASE_URL", "postgres://localhost:5432/dataservice?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	jwtSecret := envOrDefault("JWT_SECRET", "change-me-in-production")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8080")

	store, err := db.NewStore(dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	redisCache := cache.New(redisAddr, "", 0, 5*time.Minute)
	if err := redisCache.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not available: %v", err)
	}

	pipe := processor.NewPipeline(store, 30*time.Second)
	h := handler.New(store, pipe)

	authMiddleware := auth.NewMiddleware(jwtSecret, nil)

	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods("GET")

	api := r.PathPrefix("/api").Subrouter()
	api.Use(authMiddleware.Authenticate)
	h.RegisterRoutes(api)

	cfg := server.Config{
		Addr:            listenAddr,
		Handler:         r,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    15 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 30 * time.Second,
		DrainTimeout:    10 * time.Second,
		OnShutdownStart: func() {
			log.Println("main: shutdown started, notifying dependencies")
			store.Close()
		},
		OnShutdownComplete: func() {
			log.Println("main: shutdown complete")
		},
	}

	srv := server.New(cfg)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}

	// Suppress unused variable warnings
	_ = redisCache
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
