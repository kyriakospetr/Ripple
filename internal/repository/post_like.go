// Package repository provides database operations for the application.
package repository

import (
	db "Ripple/internal/models/generated"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PostLikeRepository handles database operations for post likes.
type PostLikeRepository struct {
	q *db.Queries
}

// NewPostLikeRepository creates a new PostLikeRepository
func NewPostLikeRepository(q *db.Queries) *PostLikeRepository {
	return &PostLikeRepository{q: q}
}

// Create inserts a post like to database.
func (r *PostLikeRepository) Create(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error) {
	postLike, err := r.q.CreatePostLike(ctx, *arg)
	if err != nil {
		return db.PostLike{}, normalizeDBError(err)
	}
	return postLike, nil
}

// CountByPostId counts the likes for a given post.
func (r *PostLikeRepository) CountByPostId(ctx context.Context, postID uuid.UUID) (int64, error) {
	count, err := r.q.CountPostLikes(ctx, pgtype.UUID{Bytes: postID, Valid: true})
	if err != nil {
		return -1, normalizeDBError(err)
	}
	return count, nil
}

// Delete removes the post like.
func (r *PostLikeRepository) Delete(ctx context.Context, arg *db.DeletePostLikeParams) error {
	err := r.q.DeletePostLike(ctx, *arg)
	if err != nil {
		return normalizeDBError(err)
	}
	return nil
}
