// Package utils provides utility functions for the application.
package utils

import (
	"Ripple/internal/apperrors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strings"
)

// ImageExtension returns the storage file extension for a supported image content type.
func ImageExtension(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

// ImageFormat returns the Go image decoder format for a supported image content type.
func ImageFormat(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return "jpeg", nil
	case "image/png":
		return "png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

// ValidateImageBytes verifies that a reader contains a valid image matching the expected format.
func ValidateImageBytes(r io.Reader, expectedFormat string) error {
	_, format, err := image.DecodeConfig(r)
	if err != nil {
		return apperrors.NewBadRequest("image upload must be a valid JPEG or PNG image")
	}
	if format != expectedFormat {
		return apperrors.NewBadRequest("image format does not match content_type")
	}
	return nil
}

func normalizeContentType(contentType string) string {
	return strings.ToLower(strings.TrimSpace(contentType))
}
