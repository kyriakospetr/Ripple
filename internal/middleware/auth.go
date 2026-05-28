// Package middleware provides HTTP middleware for the application.
package middleware

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"Ripple/internal/utils"

	"github.com/gin-gonic/gin"
)

// Auth validates the access token from the cookie and sets user claims in the gin context.
func Auth(cfg *config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("access_token")
		if err != nil {
			_ = c.Error(apperrors.NewUnauthorized("missing access token"))
			c.Abort()
			return
		}

		claims, err := utils.ValidateAccessToken(cfg, token)
		if err != nil {
			_ = c.Error(apperrors.NewUnauthorized("invalid or expired access token"))
			c.Abort()
			return
		}

		c.Set("user_id", claims.Subject)
		c.Next()
	}
}
