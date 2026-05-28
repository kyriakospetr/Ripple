// Package repository provides database operations for the application.
package repository

import (
	"Ripple/internal/apperrors"
	db "Ripple/internal/models/generated"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const pgUniqueViolation = "23505"

// UserRepository handles database operations for users.
type UserRepository struct {
	q *db.Queries
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(q *db.Queries) UserRepositoryInterface {
	return &UserRepository{q: q}
}

// Create inserts a new user into the database.
func (r *UserRepository) Create(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
	user, err := r.q.CreateUser(ctx, *arg)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == pgUniqueViolation {
			switch pgErr.ConstraintName {
			case "users_email_key":
				return db.User{}, apperrors.NewConflict("email already registered")
			case "users_username_key":
				return db.User{}, apperrors.NewConflict("username already taken")
			default:
				return db.User{}, apperrors.NewConflict("user already exists")
			}
		}
		return db.User{}, err
	}
	return user, nil
}

// GetActiveByID retrieves an active user by their ID.
func (r *UserRepository) GetActiveByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	user, err := r.q.GetActiveUserByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, apperrors.ErrNotFound
	}
	return user, err
}

// GetByUsername retrieves a user by their username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (db.User, error) {
	user, err := r.q.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, apperrors.ErrNotFound
	}
	return user, err
}

// GetByEmail retrieves a user by their email.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (db.User, error) {
	user, err := r.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, apperrors.ErrNotFound
	}
	return user, err
}
