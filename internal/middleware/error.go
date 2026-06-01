// Package middleware provides gin middleware for the HTTP server.
package middleware

import (
	"Ripple/internal/apperrors"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler maps errors from c.Error(...) into JSON responses.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Run handler first
		c.Next()

		// Handler returned no errors
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		switch {
		case ok:
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}

		// If not return server error
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
