// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/dto"
	"context"

	"github.com/google/uuid"
)

// FakeCommentService is a configurable comment service test double.
type FakeCommentService struct {
	CreateFn         func(ctx context.Context, userID uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error)
	EditFn           func(ctx context.Context, userID uuid.UUID, req dto.UpdateCommentRequest) (dto.CommentResponse, error)
	DeleteFn         func(ctx context.Context, userID uuid.UUID, req dto.DeleteCommentRequest) (dto.CommentResponse, error)
	ListByPostIDFn   func(ctx context.Context, req dto.ListCommentsRequest) (dto.CommentListResponse, error)
	ListByParentIDFn func(ctx context.Context, req dto.ListRepliesRequest) (dto.ReplyListResponse, error)
}

// NewFakeCommentService returns a fake comment service.
func NewFakeCommentService() *FakeCommentService {
	return &FakeCommentService{}
}

// Create calls CreateFn when set, otherwise returns a comment response fixture.
func (s *FakeCommentService) Create(ctx context.Context, userID uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error) {
	if s.CreateFn != nil {
		return s.CreateFn(ctx, userID, req)
	}
	return CommentResponse(userID), nil
}

// Edit calls EditFn when set, otherwise returns a comment response fixture.
func (s *FakeCommentService) Edit(ctx context.Context, userID uuid.UUID, req dto.UpdateCommentRequest) (dto.CommentResponse, error) {
	if s.EditFn != nil {
		return s.EditFn(ctx, userID, req)
	}
	return CommentResponse(userID), nil
}

// Delete calls DeleteFn when set, otherwise returns a comment response fixture.
func (s *FakeCommentService) Delete(ctx context.Context, userID uuid.UUID, req dto.DeleteCommentRequest) (dto.CommentResponse, error) {
	if s.DeleteFn != nil {
		return s.DeleteFn(ctx, userID, req)
	}
	return CommentResponse(userID), nil
}

// ListByPostID calls ListByPostIDFn when set, otherwise returns a single-comment page.
func (s *FakeCommentService) ListByPostID(ctx context.Context, req dto.ListCommentsRequest) (dto.CommentListResponse, error) {
	if s.ListByPostIDFn != nil {
		return s.ListByPostIDFn(ctx, req)
	}
	return dto.CommentListResponse{
		Comments: []dto.CommentWithDetailsResponse{CommentWithDetailsResponse(uuid.New())},
	}, nil
}

// ListByParentID calls ListByParentIDFn when set, otherwise returns a single-reply page.
func (s *FakeCommentService) ListByParentID(ctx context.Context, req dto.ListRepliesRequest) (dto.ReplyListResponse, error) {
	if s.ListByParentIDFn != nil {
		return s.ListByParentIDFn(ctx, req)
	}
	return dto.ReplyListResponse{
		Replies: []dto.CommentWithDetailsResponse{CommentWithDetailsResponse(uuid.New())},
	}, nil
}

// CommentResponse returns a successful comment response fixture.
func CommentResponse(userID uuid.UUID) dto.CommentResponse {
	return dto.CommentResponse{
		ID:        uuid.NewString(),
		Content:   "hello ripple",
		AuthorID:  userID.String(),
		PostID:    uuid.NewString(),
		Status:    "active",
		CreatedAt: "2026-01-01T12:00:00Z",
	}
}

// CommentWithDetailsResponse returns a successful comment with details fixture.
func CommentWithDetailsResponse(userID uuid.UUID) dto.CommentWithDetailsResponse {
	return dto.CommentWithDetailsResponse{
		ID:           uuid.NewString(),
		Content:      "hello ripple",
		AuthorID:     userID.String(),
		PostID:       uuid.NewString(),
		Status:       "active",
		CreatedAt:    "2026-01-01T12:00:00Z",
		LikesCount:   1,
		RepliesCount: 1,
	}
}
