// Package repository provides database operations for the application.
package repository

import (
	"Ripple/internal/apperrors"
	db "Ripple/internal/models/generated"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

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
		if pgErr, ok := pgError(err); ok && pgErr.Code == pgUniqueViolation {
			switch pgErr.ConstraintName {
			case "users_email_key":
				return db.User{}, apperrors.NewConflict("email already registered")
			case "users_username_key":
				return db.User{}, apperrors.NewConflict("username already taken")
			default:
				return db.User{}, apperrors.NewConflict("user already exists")
			}
		}
		return db.User{}, normalizeDBError(err)
	}
	return user, nil
}

// GetActiveByID retrieves an active user by their ID.
func (r *UserRepository) GetActiveByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	user, err := r.q.GetActiveUserByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return db.User{}, normalizeDBError(err)
	}
	return user, nil
}

// GetByUsername retrieves a user by their username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (db.User, error) {
	user, err := r.q.GetUserByUsername(ctx, username)
	if err != nil {
		return db.User{}, normalizeDBError(err)
	}
	return user, nil
}

// GetByEmail retrieves a user by their email.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (db.User, error) {
	user, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return db.User{}, normalizeDBError(err)
	}
	return user, nil
}
