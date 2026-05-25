// Package logger provides application logging
package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

// New creates and returns a configured zerolog logger
func New() zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	if os.Getenv("GIN_MODE") != "release" {
		return zerolog.New(
			zerolog.ConsoleWriter{
				Out:        os.Stderr,
				TimeFormat: time.RFC3339,
			},
		).With().Timestamp().Logger()
	}

	// production — JSON output
	return zerolog.New(os.Stderr).With().Timestamp().Logger()
}
