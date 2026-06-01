// Package middleware provides HTTP middleware for the application.
package middleware

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"Ripple/internal/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	clientTypeHeader = "X-Client-Type"
	mobileClient     = "mobile"
)

// Auth validates an access token from Authorization: Bearer for mobile clients
// or from the access cookie for browser clients, then sets user claims in context.
func Auth(cfg *config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := accessTokenFromRequest(c)
		if !ok {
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

func accessTokenFromRequest(c *gin.Context) (string, bool) {
	if isMobileClient(c) {
		return bearerToken(c.GetHeader("Authorization"))
	}

	token, err := c.Cookie("access_token")
	if err != nil || token == "" {
		return "", false
	}
	return token, true
}

func isMobileClient(c *gin.Context) bool {
	return strings.EqualFold(c.GetHeader(clientTypeHeader), mobileClient)
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "

	if !strings.HasPrefix(header, prefix) {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return token, token != ""
}
