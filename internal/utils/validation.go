// Package utils provides utility functions for the application.
package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// FormatValidationError formats server messages to user
func FormatValidationError(err error) string {
	var validationErrors validator.ValidationErrors
	ok := errors.As(err, &validationErrors)
	if !ok {
		return err.Error()
	}

	var errorList []string
	for _, e := range validationErrors {
		field := strings.ToLower(e.Field())
		switch e.Tag() {
		case "required":
			errorList = append(errorList, fmt.Sprintf("%s is required", field))
		case "min":
			errorList = append(errorList, fmt.Sprintf("%s must be at least %s characters", field, e.Param()))
		case "max":
			errorList = append(errorList, fmt.Sprintf("%s must be at most %s characters", field, e.Param()))
		case "email":
			errorList = append(errorList, fmt.Sprintf("%s must be a valid email address", field))
		case "datetime":
			errorList = append(errorList, fmt.Sprintf("%s must be in the format %s", field, e.Param()))
		default:
			errorList = append(errorList, fmt.Sprintf("%s is invalid", field))
		}
	}

	return strings.Join(errorList, ", ")
}
