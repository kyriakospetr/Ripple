// Package apperrors provides application error types.
package apperrors

import (
	"errors"
	"net/http"
)

// ErrNotFound signals a missing row. The repository translates driver-specific
// "no rows" errors into this so services don't depend on pgx/sqlc directly.
var ErrNotFound = errors.New("not found")

// AppError is an application error carrying an HTTP status and a client-safe message
type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string { return e.Message }

// NewBadRequest returns a 400 Bad Request error.
func NewBadRequest(message string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}

// NewUnauthorized returns a 401 Unauthorized error.
func NewUnauthorized(message string) *AppError {
	return &AppError{Code: http.StatusUnauthorized, Message: message}
}

// NewNotFound returns a 404 Not Found error.
func NewNotFound(message string) *AppError {
	return &AppError{Code: http.StatusNotFound, Message: message}
}

// NewConflict returns a 409 Conflict error.
func NewConflict(message string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: message}
}

// NewTooManyRequests returns a 429 Too Many Requests error.
func NewTooManyRequests(message string) *AppError {
	return &AppError{Code: http.StatusTooManyRequests, Message: message}
}
