package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smallworld/internal/api"
	"smallworld/internal/config"
	"smallworld/internal/embedding"
	"smallworld/internal/ingestion"
	"smallworld/internal/repository"
	"smallworld/internal/search"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Set up structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Update log level based on configuration
	var logLevel slog.Level
	switch cfg.LogLevel {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("starting SmallWorld server",
		"embedding_dim", cfg.EmbeddingDim,
		"max_connections", cfg.MaxConnections,
		"log_level", cfg.LogLevel)

	// Initialize database connection pool
	ctx := context.Background()
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to parse database URL", "error", err)
		os.Exit(1)
	}

	poolConfig.MaxConns = int32(cfg.MaxConnections)
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		logger.Error("failed to create database connection pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Test database connection
	if err := pool.Ping(ctx); err != nil {
		logger.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	logger.Info("database connection established")

	// Initialize repository
	repo := repository.NewPostgresRepositoryWithPool(pool)

	// Initialize embedding generator (mock for now)
	generator := embedding.NewMockGenerator(cfg.EmbeddingDim)
	logger.Info("using mock embedding generator", "dimension", cfg.EmbeddingDim)

	// Initialize ingestion service
	ingestionService := ingestion.NewService(repo, generator, logger)

	// Initialize search service
	searchService := search.NewService(repo, generator, logger)

	// Initialize API handlers
	handler := api.NewHandler(ingestionService, searchService, logger)

	// Set up HTTP router with all endpoints
	mux := http.NewServeMux()

	// Register endpoints
	mux.HandleFunc("/api/v1/ingest", handler.HandleIngest)
	mux.HandleFunc("/api/v1/search", handler.HandleSearch)
	mux.HandleFunc("/api/v1/objects/", handler.HandleGetObject)
	mux.HandleFunc("/api/v1/retry/", handler.HandleRetry)
	mux.HandleFunc("/health", handler.HandleHealth)

	// Wrap with logging middleware
	loggedMux := loggingMiddleware(mux, logger)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      loggedMux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("HTTP server starting", "addr", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	// Set up graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Wait for shutdown signal or server error
	select {
	case err := <-serverErrors:
		logger.Error("server error", "error", err)
		os.Exit(1)

	case sig := <-shutdown:
		logger.Info("shutdown signal received", "signal", sig)

		// Give outstanding requests 30 seconds to complete
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			if err := server.Close(); err != nil {
				logger.Error("forced shutdown failed", "error", err)
			}
			os.Exit(1)
		}

		logger.Info("server stopped gracefully")
	}
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the next handler
		next.ServeHTTP(wrapped, r)

		// Log the request
		duration := time.Since(start)
		logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.statusCode,
			"duration_ms", duration.Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

