// Package server provides the HTTP server and its dependencies.
package server

import (
	"Ripple/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Server holds the application dependencies and configuration.
type Server struct {
	config      *config.Config
	db          *pgx.Conn
	redisClient *redis.Client
	logger      zerolog.Logger
}

// New creates and returns a new server
func New(cfg *config.Config, db *pgx.Conn, redisClient *redis.Client, logger zerolog.Logger) *Server {
	return &Server{
		config:      cfg,
		db:          db,
		redisClient: redisClient,
		logger:      logger,
	}
}

// SetupRoutes configures and returns the application router with all routes registered.
func (s *Server) SetupRoutes() *gin.Engine {
	router := gin.New()

	router.Use(gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
