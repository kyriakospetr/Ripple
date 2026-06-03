// Package repository provides database operations for the application.
package repository

import (
	db "Ripple/internal/models/generated"
	"context"
)

// PostRepository handles database operations for posts.
type PostRepository struct {
	q *db.Queries
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(q *db.Queries) *PostRepository {
	return &PostRepository{q: q}
}

// Create inserts a new post to the database
func (r *PostRepository) Create(ctx context.Context, arg *db.CreatePostParams) (db.Post, error) {
	post, err := r.q.CreatePost(ctx, *arg)
	if err != nil {
		return db.Post{}, err
	}
	return post, nil
}

// ListPublished returns active posts chronologically
func (r *PostRepository) ListPublished(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.GetPublishedPostsRow, error) {
	posts, err := r.q.GetPublishedPosts(ctx, *arg)
	if err != nil {
		return nil, err
	}
	return posts, nil
}
