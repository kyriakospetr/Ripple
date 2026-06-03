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

// FakePostRepository is a configurable post repository test double.
type FakePostRepository struct {
	CreateFn        func(ctx context.Context, arg *db.CreatePostParams) (db.Post, error)
	ListPublishedFn func(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.GetPublishedPostsRow, error)
}

// NewFakePostRepository returns a fake post repository with default successful behavior.
func NewFakePostRepository() *FakePostRepository {
	return &FakePostRepository{}
}

// Create calls CreateFn when set, otherwise returns a post populated from create params.
func (r *FakePostRepository) Create(ctx context.Context, arg *db.CreatePostParams) (db.Post, error) {
	if r.CreateFn != nil {
		return r.CreateFn(ctx, arg)
	}
	return PostFromCreateParams(arg), nil
}

// ListPublished calls ListPublishedFn when set, otherwise returns an empty feed.
func (r *FakePostRepository) ListPublished(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.GetPublishedPostsRow, error) {
	if r.ListPublishedFn != nil {
		return r.ListPublishedFn(ctx, arg)
	}
	return []db.GetPublishedPostsRow{}, nil
}

// PostFromCreateParams returns a post fixture populated from create params.
func PostFromCreateParams(arg *db.CreatePostParams) db.Post {
	post := TestPost()
	post.CreatorID = arg.CreatorID
	post.Content = arg.Content
	post.ImageKey = arg.ImageKey
	return post
}

// TestPost returns a deterministic post fixture.
func TestPost() db.Post {
	userID := uuid.New()
	postID := uuid.New()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	return db.Post{
		ID:        pgtype.UUID{Bytes: postID, Valid: true},
		Content:   pgtype.Text{String: "hello ripple", Valid: true},
		ImageKey:  pgtype.Text{String: "posts/" + userID.String() + "/image.png", Valid: true},
		Status:    db.PostStatusPublished,
		CreatorID: pgtype.UUID{Bytes: userID, Valid: true},
		CreatedAt: pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt: pgtype.Timestamp{Time: now, Valid: true},
	}
}

// TestPostWithDetails returns a deterministic post with details fixture.
func TestPostWithDetails() db.GetPublishedPostsRow {
	userID := uuid.New()
	postID := uuid.New()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	return db.GetPublishedPostsRow{
		ID:            pgtype.UUID{Bytes: postID, Valid: true},
		Content:       pgtype.Text{String: "hello ripple", Valid: true},
		ImageKey:      pgtype.Text{String: "posts/" + userID.String() + "/image.png", Valid: true},
		Status:        db.PostStatusPublished,
		CreatorID:     pgtype.UUID{Bytes: userID, Valid: true},
		CreatedAt:     pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt:     pgtype.Timestamp{Time: now, Valid: true},
		LikesCount:    1,
		CommentsCount: 1,
	}
}

// FakePostService is a configurable post service test double.
type FakePostService struct {
	CreateFn                   func(ctx context.Context, userID uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error)
	ListPublishedFn            func(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error)
	CreatePostImageUploadURLFn func(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error)
}

// NewFakePostService returns a fake post service.
func NewFakePostService() *FakePostService {
	return &FakePostService{}
}

// Create calls CreateFn when set, otherwise returns PostResponse.
func (s *FakePostService) Create(ctx context.Context, userID uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error) {
	if s.CreateFn != nil {
		return s.CreateFn(ctx, userID, req)
	}
	return PostResponse(userID), nil
}

// ListPublished calls ListPublishedFn when set, otherwise returns a single-post feed.
func (s *FakePostService) ListPublished(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error) {
	if s.ListPublishedFn != nil {
		return s.ListPublishedFn(ctx, req)
	}
	return dto.PostFeedResponse{
		Posts: []dto.PostWithDetailsResponse{PostWithDetailsResponse(uuid.New())},
	}, nil
}

// CreatePostImageUploadURL calls CreatePostImageUploadURLFn when set, otherwise returns an upload URL fixture.
func (s *FakePostService) CreatePostImageUploadURL(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error) {
	if s.CreatePostImageUploadURLFn != nil {
		return s.CreatePostImageUploadURLFn(ctx, userID, req)
	}
	return dto.PostImageUploadURLResponse{
		UploadURL: "https://storage.test/upload/posts/" + userID.String() + "/image.png",
		ImageKey:  "posts/" + userID.String() + "/image.png",
	}, nil
}

// PostResponse returns a successful post response fixture.
func PostResponse(userID uuid.UUID) dto.PostResponse {
	imageKey := "posts/" + userID.String() + "/image.png"
	return dto.PostResponse{
		ID:        uuid.NewString(),
		Content:   "hello ripple",
		ImageKey:  imageKey,
		ImageURL:  "https://storage.test/ripple-test/" + imageKey,
		CreatorID: userID.String(),
		CreatedAt: "2026-01-01T12:00:00Z",
	}
}

// PostWithDetailsResponse returns a successful post response fixture.
func PostWithDetailsResponse(userID uuid.UUID) dto.PostWithDetailsResponse {
	imageKey := "posts/" + userID.String() + "/image.png"
	return dto.PostWithDetailsResponse{
		ID:            uuid.NewString(),
		Content:       "hello ripple",
		ImageKey:      imageKey,
		ImageURL:      "https://storage.test/ripple-test/" + imageKey,
		CreatorID:     userID.String(),
		CreatedAt:     "2026-01-01T12:00:00Z",
		LikesCount:    1,
		CommentsCount: 1,
	}
}
