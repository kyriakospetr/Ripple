// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// FakePostLikeRepository is a configurable post like repository test double.
type FakePostLikeRepository struct {
	CreateFn        func(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error)
	CountByPostIdFn func(ctx context.Context, postID uuid.UUID) (int64, error)
	DeleteFn        func(ctx context.Context, arg *db.DeletePostLikeParams) error
}

// NewFakePostLikeRepository returns a fake post like repository with default successful behavior.
func NewFakePostLikeRepository() *FakePostLikeRepository {
	return &FakePostLikeRepository{}
}

// Create calls CreateFn when set, otherwise returns a profile populated from create params.
func (r *FakePostLikeRepository) Create(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error) {
	if r.CreateFn != nil {
		return r.CreateFn(ctx, arg)
	}
	return PostLikeParams(arg), nil
}

// CountByPostId calls CountByPostIdFn when set, otherwise returns a post like populated from create params.
func (r *FakePostLikeRepository) CountByPostId(ctx context.Context, postID uuid.UUID) (int64, error) {
	if r.CountByPostIdFn != nil {
		return r.CountByPostIdFn(ctx, postID)
	}
	return -1, nil
}

// Delete calls DeleteFn when set otherwise returns nil
func (r *FakePostLikeRepository) Delete(ctx context.Context, arg *db.DeletePostLikeParams) error {
	if r.DeleteFn != nil {
		return r.DeleteFn(ctx, arg)
	}
	return nil
}

// PostLikeParams returns a post like fixture populated from  params.
func PostLikeParams(arg *db.CreatePostLikeParams) db.PostLike {
	postLike := TestPostLike()
	postLike.UserID = arg.UserID
	postLike.PostID = arg.PostID
	return postLike
}

// TestPostLike returns a deterministic post like fixture.
func TestPostLike() db.PostLike {
	userID := uuid.New()
	postID := uuid.New()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	return db.PostLike{
		UserID:    pgtype.UUID{Bytes: userID, Valid: true},
		PostID:    pgtype.UUID{Bytes: postID, Valid: true},
		CreatedAt: pgtype.Timestamp{Time: now, Valid: true},
	}
}

// FakePostLikeService is a configurable post-like service test double.
type FakePostLikeService struct {
	CreateFn        func(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
	CountByPostIdFn func(ctx context.Context, req dto.PostLikeRequest) (int64, error)
	DeleteFn        func(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
}

// NewFakePostLikeService returns a fake post like service with default successful behavior.
func NewFakePostLikeService() *FakePostLikeService {
	return &FakePostLikeService{}
}

// Create calls CreateFn when set, otherwise returns nil.
func (s *FakePostLikeService) Create(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error {
	if s.CreateFn != nil {
		return s.CreateFn(ctx, userID, req)
	}
	return nil
}

// CountByPostId calls CountByPostIdFn when set,otherwise returns -1 and nil.
func (s *FakePostLikeService) CountByPostId(ctx context.Context, req dto.PostLikeRequest) (int64, error) {
	if s.CountByPostIdFn != nil {
		return s.CountByPostIdFn(ctx, req)
	}
	return -1, nil
}

// Delete calls DeleteFn when set otherwise returns nil
func (s *FakePostLikeService) Delete(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error {
	if s.DeleteFn != nil {
		return s.DeleteFn(ctx, userID, req)
	}
	return nil
}
