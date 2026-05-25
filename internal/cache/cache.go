// Package cache provides Redis cache connection setup
package cache

import (
	"Ripple/internal/config"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// New initializes and returns the redis client
func New(cfg *config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return client, nil
}
