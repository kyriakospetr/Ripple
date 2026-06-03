// Package server provides the HTTP server and its dependencies.
package server

import (
	"Ripple/internal/config"
	"Ripple/internal/handlers"
	"Ripple/internal/middleware"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"Ripple/internal/services"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Server holds the application dependencies and configuration.
type Server struct {
	config                *config.Config
	db                    *pgx.Conn
	redisClient           *redis.Client
	internalStorageClient *minio.Client
	publicStorageClient   *minio.Client
	logger                zerolog.Logger
}

// New creates and returns a new server
func New(cfg *config.Config, database *pgx.Conn, redisClient *redis.Client, internalStorageClient, publicStorageClient *minio.Client, logger zerolog.Logger) *Server {
	return &Server{
		config:                cfg,
		db:                    database,
		redisClient:           redisClient,
		internalStorageClient: internalStorageClient,
		publicStorageClient:   publicStorageClient,
		logger:                logger,
	}
}

// setupValidator registers a TagNameFunc so that validation error messages use the
// JSON field name (e.g. "last_name") rather than the Go struct field name ("LastName").
func setupValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

// SetupRoutes configures and returns the application router with all routes registered.
func (s *Server) SetupRoutes() *gin.Engine {
	setupValidator()
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.RateLimit(s.redisClient, s.logger, 600, time.Minute))

	queries := db.New(s.db)
	userRepo := repository.NewUserRepository(queries)

	authService := services.NewAuthService(userRepo, &s.config.JWT, s.redisClient, s.logger)
	authHandler := handlers.NewAuthHandler(authService, &s.config.JWT)

	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	storageService := services.NewStorageService(s.internalStorageClient, s.publicStorageClient, &s.config.Storage)

	userProfileRepo := repository.NewUserProfileRepository(queries)
	userProfileService := services.NewUserProfileService(userProfileRepo, storageService)
	userProfileHandler := handlers.NewUserProfileHandler(userProfileService)

	postRepo := repository.NewPostRepository(queries)
	postService := services.NewPostService(postRepo, storageService)
	postHandler := handlers.NewPostHandler(postService)

	commentRepo := repository.NewCommentRepository(queries)
	commentService := services.NewCommentService(commentRepo)
	commentHandler := handlers.NewCommentHandler(commentService)

	v1 := router.Group("/api/v1")
	{
		signInLimit := middleware.RateLimit(s.redisClient, s.logger, 5, time.Minute)

		auth := v1.Group("/auth")
		auth.POST("/signup", authHandler.SignUp)
		auth.POST("/signin", signInLimit, authHandler.SignIn)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/signout", middleware.Auth(&s.config.JWT), authHandler.SignOut)

		users := v1.Group("/users")
		users.Use(middleware.Auth(&s.config.JWT))
		users.GET("/me", userHandler.Me)
		users.GET("/me/profile", userProfileHandler.Get)
		users.POST("/me/profile", userProfileHandler.Create)
		users.PATCH("/me/profile", userProfileHandler.Update)
		users.POST("/me/profile/avatar/upload-url", userProfileHandler.CreateAvatarUploadURL)

		posts := v1.Group("/posts")
		posts.Use(middleware.Auth(&s.config.JWT))
		posts.GET("", postHandler.ListPublished)
		posts.POST("", postHandler.Create)
		posts.POST("/image/upload-url", postHandler.CreateImageUploadURL)

		comments := v1.Group("/comments")
		comments.Use(middleware.Auth(&s.config.JWT))
		comments.GET("", commentHandler.ListByPostID)
		comments.POST("", commentHandler.Create)
		comments.PATCH("", commentHandler.Edit)
		comments.DELETE("", commentHandler.Delete)
		comments.GET("/replies", commentHandler.ListByParentID)
	}
	return router
}
