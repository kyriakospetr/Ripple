// Package repository defines database access contracts and implementations.
package repository

import (
	db "Ripple/internal/models/generated"
	"context"
)

// CommentRepository handles database operations for comments.
type CommentRepository struct {
	q *db.Queries
}

// NewCommentRepository creates a new CommentRepository
func NewCommentRepository(q *db.Queries) *CommentRepository {
	return &CommentRepository{q: q}
}

// Create inserts a new comment to the database.
func (r *CommentRepository) Create(ctx context.Context, arg *db.CreateCommentParams) (db.Comment, error) {
	comment, err := r.q.CreateComment(ctx, *arg)
	if err != nil {
		return db.Comment{}, normalizeDBError(err)
	}
	return comment, nil
}

// Edit updates a comment from the database.
func (r *CommentRepository) Edit(ctx context.Context, arg *db.UpdateCommentParams) (db.Comment, error) {
	comment, err := r.q.UpdateComment(ctx, *arg)
	if err != nil {
		return db.Comment{}, normalizeDBError(err)
	}
	return comment, nil
}

// Delete soft deletes a comment from the database.
func (r *CommentRepository) Delete(ctx context.Context, arg *db.DeleteCommentParams) (db.Comment, error) {
	comment, err := r.q.DeleteComment(ctx, *arg)
	if err != nil {
		return db.Comment{}, normalizeDBError(err)
	}
	return comment, nil
}

// ListByPostID lists comments with number of likes and replies by a specific post from the database.
func (r *CommentRepository) ListByPostID(ctx context.Context, arg *db.GetCommentsByPostIdParams) ([]db.GetCommentsByPostIdRow, error) {
	comments, err := r.q.GetCommentsByPostId(ctx, *arg)
	if err != nil {
		return nil, normalizeDBError(err)
	}
	return comments, nil
}

// ListByParentID lists comments with number of likes and replies by their parent id.
func (r *CommentRepository) ListByParentID(ctx context.Context, arg *db.GetRepliesByCommentIdParams) ([]db.GetRepliesByCommentIdRow, error) {
	replies, err := r.q.GetRepliesByCommentId(ctx, *arg)
	if err != nil {
		return nil, normalizeDBError(err)
	}
	return replies, nil
}
