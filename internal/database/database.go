// Package database provides database connection setup
package database

import (
	"Ripple/internal/config"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// New opens a PostgreSQL connection from application config.
func New(cfg *config.DatabaseConfig) (*pgx.Conn, error) {
	// Σωστό — pgx style (URL format):
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode,
	)

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return conn, nil
}
