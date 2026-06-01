// Package repository provides database operations for the application.
package repository

import (
	"Ripple/internal/apperrors"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
	pgCheckViolation      = "23514"
)

func normalizeDBError(err error) error {
	if err == nil {
		return nil
	}

	pgErr, isPgErr := pgError(err)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return apperrors.NewNotFound("not found")
	case isPgErr && pgErr.Code == pgUniqueViolation:
		return apperrors.NewConflict("resource already exists")
	case isPgErr && pgErr.Code == pgForeignKeyViolation:
		return apperrors.NewBadRequest("invalid reference")
	case isPgErr && pgErr.Code == pgCheckViolation:
		return apperrors.NewBadRequest("invalid value")
	}

	return err
}

func pgError(err error) (*pgconn.PgError, bool) {
	return errors.AsType[*pgconn.PgError](err)
}
