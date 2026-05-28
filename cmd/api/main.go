// Package main starts the Ripple API server.
package main

import (
	"Ripple/internal/cache"
	"Ripple/internal/config"
	"Ripple/internal/database"
	"Ripple/internal/logger"
	"Ripple/internal/server"
	"Ripple/internal/storage"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func main() {
	log := logger.New()
	if err := run(log); err != nil {
		log.Fatal().Err(err).Msg("fatal error")
	}
}

// run contains all startup logic so that defers execute on every exit path,
func run(log zerolog.Logger) error {

	// Config
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Database
	db, err := database.New(&cfg.Database)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		if closeErr := db.Close(context.Background()); closeErr != nil {
			log.Error().Err(closeErr).Msg("failed to close database")
		}
	}()

	// Redis
	redisClient, err := cache.New(&cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	defer func() {
		if closeErr := redisClient.Close(); closeErr != nil {
			log.Error().Err(closeErr).Msg("failed to close redis")
		}
	}()

	// Storage
	internalStorageClient, err := storage.NewInternal(&cfg.Storage)
	if err != nil {
		return fmt.Errorf("connect to storage: %w", err)
	}
	publicStorageClient, err := storage.NewPublic(&cfg.Storage)
	if err != nil {
		return fmt.Errorf("connect to public storage: %w", err)
	}
	// GinMode
	gin.SetMode(cfg.Server.GinMode)

	// Server & Router
	srv := server.New(cfg, db, redisClient, internalStorageClient, publicStorageClient, log)
	rtr := srv.SetupRoutes()

	// HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      rtr,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Goroutine
	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("starting server")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	// Channel
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Finish the remaining requests in 5 seconds else drop them
	log.Info().Msg("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	log.Info().Msg("server stopped")
	return nil
}
