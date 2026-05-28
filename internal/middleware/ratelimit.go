// Package middleware provides HTTP middleware for the application.
package middleware

import (
	"Ripple/internal/apperrors"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// RateLimit returns a Gin middleware that allows at most `limit` requests per `window`
// from each client IP, scoped by the request path. Counters live in Redis with a TTL
func RateLimit(rdb *redis.Client, logger zerolog.Logger, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "ratelimit:" + c.FullPath() + ":" + c.ClientIP()

		count, err := rdb.Incr(c.Request.Context(), key).Result()
		if err != nil {
			logger.Error().Err(err).Str("key", key).Msg("rate limit redis error, allowing request")
			c.Next()
			return
		}
		if count == 1 {
			if err := rdb.Expire(c.Request.Context(), key, window).Err(); err != nil {
				logger.Error().Err(err).Str("key", key).Msg("failed to set rate limit expiration")
			}
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		remaining := max(int64(limit)-count, 0)
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))

		if count > int64(limit) {
			_ = c.Error(apperrors.NewTooManyRequests("too many requests, try again later"))
			c.Abort()
			return
		}

		c.Next()
	}
}
