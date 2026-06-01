// Package repository defines database access contracts and implementations.
package repository

import (
	db "Ripple/internal/models/generated"
	"context"

	"github.com/google/uuid"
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
		return db.UserProfile{}, normalizeDBError(err)
	}
	return userProfile, nil
}

// GetByActiveUserID retrieves an active user profile by their ID.
func (r *UserProfileRepository) GetByActiveUserID(ctx context.Context, userID uuid.UUID) (db.UserProfile, error) {
	userProfile, err := r.q.GetActiveUserProfileByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return db.UserProfile{}, normalizeDBError(err)
	}
	return userProfile, nil
}

// UpdateByActiveUserId updates an active user profile by their ID.
func (r *UserProfileRepository) UpdateByActiveUserId(ctx context.Context, arg *db.UpdateActiveUserProfileParams) (db.UserProfile, error) {
	userProfile, err := r.q.UpdateActiveUserProfile(ctx, *arg)
	if err != nil {
		return db.UserProfile{}, normalizeDBError(err)
	}
	return userProfile, nil
}
