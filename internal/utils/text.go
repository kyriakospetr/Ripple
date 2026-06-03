package utils

import (
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// NormalizeOptionalString trims a string pointer and treats blank values as nil.
func NormalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// OptionalText converts an optional string into a pgtype.Text value.
func OptionalText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}
