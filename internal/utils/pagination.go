// Package utils provides utility functions for the application.
package utils

import (
	"Ripple/internal/apperrors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FormatCursor creates a stable cursor from the row ordering fields.
func FormatCursor(createdAt time.Time, id uuid.UUID) string {
	return fmt.Sprintf("%s|%s", createdAt.UTC().Format(time.RFC3339Nano), id.String())
}

// ParseCursor parses a cursor created by FormatCursor.
func ParseCursor(cursor string) (time.Time, uuid.UUID, error) {
	parts := strings.Split(cursor, "|")
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}

	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}
	return createdAt, id, nil
}

// BoundedLimit returns a request limit clamped to the configured default and maximum.
func BoundedLimit(limit, defaultLimit, maxLimit int32) int32 {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}
