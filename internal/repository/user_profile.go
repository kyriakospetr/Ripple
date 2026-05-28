// Package repository defines database access contracts and implementations.
package repository

import (
	"Ripple/internal/apperrors"
	db "Ripple/internal/models/generated"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// UserProfileRepository handles database operations for user profiles.
type UserProfileRepository struct {
	q *db.Queries
}

// NewUserProfileRepository creates a repository backed by sqlc profile queries.
func NewUserProfileRepository(q *db.Queries) *UserProfileRepository {
	return &UserProfileRepository{q: q}
}

// Create inserts new user profile data.
func (r *UserProfileRepository) Create(ctx context.Context, arg *db.CreateActiveUserProfileParams) (db.UserProfile, error) {
	userProfile, err := r.q.CreateActiveUserProfile(ctx, *arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.UserProfile{}, apperrors.ErrNotFound
		}
		return db.UserProfile{}, err
	}
	return userProfile, nil
}

// GetByActiveUserID retrieves an active user profile by their ID.
func (r *UserProfileRepository) GetByActiveUserID(ctx context.Context, userId uuid.UUID) (db.UserProfile, error) {
	userProfile, err := r.q.GetActiveUserProfileByUserID(ctx, pgtype.UUID{Bytes: userId, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.UserProfile{}, apperrors.ErrNotFound
	}
	return userProfile, err
}

// UpdateByActiveUserId updates an active user profile by their ID.
func (r *UserProfileRepository) UpdateByActiveUserId(ctx context.Context, arg *db.UpdateActiveUserProfileParams) (db.UserProfile, error) {
	userProfile, err := r.q.UpdateActiveUserProfile(ctx, *arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.UserProfile{}, apperrors.ErrNotFound
		}
		return db.UserProfile{}, err
	}
	return userProfile, nil
}
