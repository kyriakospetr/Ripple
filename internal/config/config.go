// Package config provides application configuration loading
package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// minJWTSecretBytes is the minimum acceptable length for HS256 secrets.
// HMAC-SHA256 produces a 256-bit (32-byte) MAC; using a shorter key
// reduces brute-force resistance below the algorithm's design strength.
const minJWTSecretBytes = 32

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Redis    RedisConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port    string
	GinMode string
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Name     string
	SSLMode  string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Issuer                string
	RefreshSecret         string
	RefreshTokenExpiresIn time.Duration
	AccessSecret          string
	AccessTokenExpiresIn  time.Duration
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

// New reads configuration from environment variables and returns a Config
func New() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	accessTokenExpiresIn, err := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRES_IN", "15m"))
	if err != nil {
		return nil, err
	}
	refreshTokenExpiresIn, err := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRES_IN", "168h"))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:    getEnv("PORT", "3000"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DATABASE_HOST", ""),
			Port:     getEnv("DATABASE_PORT", ""),
			Username: getEnv("DATABASE_USERNAME", ""),
			Password: getEnv("DATABASE_PASSWORD", ""),
			Name:     getEnv("DATABASE_NAME", ""),
			SSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Issuer:                getEnv("JWT_ISSUER", ""),
			RefreshSecret:         getEnv("JWT_REFRESH_SECRET", ""),
			RefreshTokenExpiresIn: refreshTokenExpiresIn,
			AccessTokenExpiresIn:  accessTokenExpiresIn,
			AccessSecret:          getEnv("JWT_ACCESS_SECRET", ""),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", ""),
			Port:     getEnv("REDIS_PORT", ""),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
	}

	if err := validateJWTConfig(&cfg.JWT); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validateJWTConfig enforces RFC 8725 §3.5 (sufficient key entropy) and §3.12
// (mutually exclusive keys for different token kinds).
func validateJWTConfig(cfg *JWTConfig) error {
	if cfg.Issuer == "" {
		return errors.New("JWT_ISSUER must be set")
	}
	if len(cfg.AccessSecret) < minJWTSecretBytes {
		return fmt.Errorf("JWT_ACCESS_SECRET must be at least %d bytes", minJWTSecretBytes)
	}
	if len(cfg.RefreshSecret) < minJWTSecretBytes {
		return fmt.Errorf("JWT_REFRESH_SECRET must be at least %d bytes", minJWTSecretBytes)
	}
	if cfg.AccessSecret == cfg.RefreshSecret {
		return errors.New("JWT_ACCESS_SECRET and JWT_REFRESH_SECRET must differ")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
