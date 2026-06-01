// Package repository defines database access contracts and implementations.
package repository

import (
	"context"

	db "Ripple/internal/models/generated"

	"github.com/google/uuid"
)

// UserRepositoryInterface defines persistence operations needed by user-related services.
type UserRepositoryInterface interface {
	Create(ctx context.Context, arg *db.CreateUserParams) (db.User, error)
	GetActiveByID(ctx context.Context, id uuid.UUID) (db.User, error)
	GetByUsername(ctx context.Context, username string) (db.User, error)
	GetByEmail(ctx context.Context, email string) (db.User, error)
}

// UserProfileRepositoryInterface defines persistence operations needed by user profile related services.
type UserProfileRepositoryInterface interface {
	Create(ctx context.Context, arg *db.CreateActiveUserProfileParams) (db.UserProfile, error)
	GetByActiveUserID(ctx context.Context, userId uuid.UUID) (db.UserProfile, error)
	UpdateByActiveUserId(ctx context.Context, arg *db.UpdateActiveUserProfileParams) (db.UserProfile, error)
}

// PostRepositoryInterface defines persistence operations needed by post-related services.
type PostRepositoryInterface interface {
	Create(ctx context.Context, arg *db.CreatePostParams) (db.Post, error)
	ListPublished(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.Post, error)
}

// PostLikeRepositoryInterface defines persistence operations needed by post likes-related services.
type PostLikeRepositoryInterface interface {
	Create(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error)
	CountByPostId(ctx context.Context, postID uuid.UUID) (int64, error)
	Delete(ctx context.Context, arg *db.DeletePostLikeParams) error
}
