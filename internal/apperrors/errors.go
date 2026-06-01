// Package apperrors provides application error types.
package apperrors

import (
	"errors"
	"net/http"
)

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

// IsNotFound reports whether err maps to a 404 Not Found response.
func IsNotFound(err error) bool {
	appErr, ok := errors.AsType[*AppError](err)
	return ok && appErr.Code == http.StatusNotFound
}

// NewConflict returns a 409 Conflict error.
func NewConflict(message string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: message}
}

// NewTooManyRequests returns a 429 Too Many Requests error.
func NewTooManyRequests(message string) *AppError {
	return &AppError{Code: http.StatusTooManyRequests, Message: message}
}
