// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"Ripple/internal/utils"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	defaultCommentLimit = int32(20)
	maxCommentLimit     = int32(50)
)

// CommentService handles comment business operations.
type CommentService struct {
	r repository.CommentsRepositoryInterface
}

// NewCommentService creates a CommentService with its dependencies.
func NewCommentService(r repository.CommentsRepositoryInterface) *CommentService {
	return &CommentService{r: r}
}

// Create creates a comment for a user.
func (s *CommentService) Create(ctx context.Context, userID uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error) {
	postID, err := uuid.Parse(req.PostID)
	if err != nil {
		return dto.CommentResponse{}, err
	}

	var parentID pgtype.UUID
	if req.ParentID != nil {
		id, parseErr := uuid.Parse(*req.ParentID)
		if parseErr != nil {
			return dto.CommentResponse{}, apperrors.NewBadRequest("invalid parent_id")
		}
		parentID = pgtype.UUID{Bytes: id, Valid: true}
	}

	comment, err := s.r.Create(ctx, &db.CreateCommentParams{
		Content:  req.Content,
		AuthorID: pgtype.UUID{Bytes: userID, Valid: true},
		PostID:   pgtype.UUID{Bytes: postID, Valid: true},
		ParentID: parentID,
	})
	if err != nil {
		return dto.CommentResponse{}, err
	}

	return toCommentResponse(&comment), nil
}

// Edit edits a comment for a user.
func (s *CommentService) Edit(ctx context.Context, userID uuid.UUID, req dto.UpdateCommentRequest) (dto.CommentResponse, error) {
	postID, err := uuid.Parse(req.PostID)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	comment, err := s.r.Edit(ctx, &db.UpdateCommentParams{
		ID:       pgtype.UUID{Bytes: postID, Valid: true},
		Content:  req.Content,
		AuthorID: pgtype.UUID{Bytes: userID, Valid: true},
	})

	if err != nil {
		return dto.CommentResponse{}, err
	}

	return toCommentResponse(&comment), nil
}

// Delete removes a user comment.
func (s *CommentService) Delete(ctx context.Context, userID uuid.UUID, req dto.DeleteCommentRequest) (dto.CommentResponse, error) {
	postID, err := uuid.Parse(req.PostID)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	comment, err := s.r.Delete(ctx, &db.DeleteCommentParams{
		ID:       pgtype.UUID{Bytes: postID, Valid: true},
		AuthorID: pgtype.UUID{Bytes: userID, Valid: true},
	})

	if err != nil {
		return dto.CommentResponse{}, err
	}

	return toCommentResponse(&comment), nil
}

// ListByPostID returns comments for a post in order.
func (s *CommentService) ListByPostID(ctx context.Context, req dto.ListCommentsRequest) (dto.CommentListResponse, error) {
	params, err := getCommentsByPostParams(req)
	if err != nil {
		return dto.CommentListResponse{}, err
	}

	comments, err := s.r.ListByPostID(ctx, &params)
	if err != nil {
		return dto.CommentListResponse{}, err
	}

	limit := int(utils.BoundedLimit(req.Limit, defaultCommentLimit, maxCommentLimit))
	hasNext := len(comments) > limit
	if hasNext {
		comments = comments[:limit]
	}

	res := dto.CommentListResponse{
		Comments: make([]dto.CommentWithDetailsResponse, 0, len(comments)),
	}
	for i := range comments {
		res.Comments = append(res.Comments, toCommentWithDetailsResponse(&comments[i]))
	}
	if hasNext && len(comments) > 0 {
		res.NextCursor = commentCursor(comments[len(comments)-1].CreatedAt, comments[len(comments)-1].ID)
	}
	return res, nil
}

// ListByParentID returns replies for a parent comment in order.
func (s *CommentService) ListByParentID(ctx context.Context, req dto.ListRepliesRequest) (dto.ReplyListResponse, error) {
	params, err := getRepliesByCommentParams(req)
	if err != nil {
		return dto.ReplyListResponse{}, err
	}

	replies, err := s.r.ListByParentID(ctx, &params)
	if err != nil {
		return dto.ReplyListResponse{}, err
	}

	limit := int(utils.BoundedLimit(req.Limit, defaultCommentLimit, maxCommentLimit))
	hasNext := len(replies) > limit
	if hasNext {
		replies = replies[:limit]
	}

	res := dto.ReplyListResponse{
		Replies: make([]dto.CommentWithDetailsResponse, 0, len(replies)),
	}
	for i := range replies {
		res.Replies = append(res.Replies, toReplyWithDetailsResponse(&replies[i]))
	}
	if hasNext && len(replies) > 0 {
		res.NextCursor = commentCursor(replies[len(replies)-1].CreatedAt, replies[len(replies)-1].ID)
	}
	return res, nil
}

func getCommentsByPostParams(req dto.ListCommentsRequest) (db.GetCommentsByPostIdParams, error) {
	postID, err := uuid.Parse(req.PostID)
	if err != nil {
		return db.GetCommentsByPostIdParams{}, apperrors.NewBadRequest("invalid post_id")
	}

	limit := utils.BoundedLimit(req.Limit, defaultCommentLimit, maxCommentLimit)
	params := db.GetCommentsByPostIdParams{
		PostID: pgtype.UUID{Bytes: postID, Valid: true},
		Limit:  limit + 1,
	}
	if req.Cursor == "" {
		return params, nil
	}

	createdAt, id, err := utils.ParseCursor(req.Cursor)
	if err != nil {
		return db.GetCommentsByPostIdParams{}, err
	}
	params.CursorTime = pgtype.Timestamp{Time: createdAt, Valid: true}
	params.CursorID = pgtype.UUID{Bytes: id, Valid: true}
	return params, nil
}

func getRepliesByCommentParams(req dto.ListRepliesRequest) (db.GetRepliesByCommentIdParams, error) {
	parentID, err := uuid.Parse(req.ParentID)
	if err != nil {
		return db.GetRepliesByCommentIdParams{}, apperrors.NewBadRequest("invalid parent_id")
	}

	limit := utils.BoundedLimit(req.Limit, defaultCommentLimit, maxCommentLimit)
	params := db.GetRepliesByCommentIdParams{
		ParentID: pgtype.UUID{Bytes: parentID, Valid: true},
		Limit:    limit + 1,
	}
	if req.Cursor == "" {
		return params, nil
	}

	createdAt, id, err := utils.ParseCursor(req.Cursor)
	if err != nil {
		return db.GetRepliesByCommentIdParams{}, err
	}
	params.CursorTime = pgtype.Timestamp{Time: createdAt, Valid: true}
	params.CursorID = pgtype.UUID{Bytes: id, Valid: true}
	return params, nil
}

func toCommentResponse(comment *db.Comment) dto.CommentResponse {
	res := dto.CommentResponse{
		ID:       uuid.UUID(comment.ID.Bytes).String(),
		Content:  comment.Content,
		AuthorID: uuid.UUID(comment.AuthorID.Bytes).String(),
		PostID:   uuid.UUID(comment.PostID.Bytes).String(),
		Status:   string(comment.Status),
	}
	if comment.ParentID.Valid {
		res.ParentID = new(uuid.UUID(comment.ParentID.Bytes).String())
	}
	if comment.CreatedAt.Valid {
		res.CreatedAt = comment.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	if comment.UpdatedAt.Valid {
		res.UpdatedAt = comment.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}
	return res
}

func toCommentWithDetailsResponse(comment *db.GetCommentsByPostIdRow) dto.CommentWithDetailsResponse {
	res := dto.CommentWithDetailsResponse{
		ID:           uuid.UUID(comment.ID.Bytes).String(),
		Content:      comment.Content,
		AuthorID:     uuid.UUID(comment.AuthorID.Bytes).String(),
		PostID:       uuid.UUID(comment.PostID.Bytes).String(),
		Status:       string(comment.Status),
		LikesCount:   comment.LikesCount,
		RepliesCount: comment.RepliesCount,
	}
	if comment.ParentID.Valid {
		res.ParentID = new(uuid.UUID(comment.ParentID.Bytes).String())
	}
	if comment.CreatedAt.Valid {
		res.CreatedAt = comment.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	if comment.UpdatedAt.Valid {
		res.UpdatedAt = comment.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}
	return res
}

func toReplyWithDetailsResponse(reply *db.GetRepliesByCommentIdRow) dto.CommentWithDetailsResponse {
	res := dto.CommentWithDetailsResponse{
		ID:         uuid.UUID(reply.ID.Bytes).String(),
		Content:    reply.Content,
		AuthorID:   uuid.UUID(reply.AuthorID.Bytes).String(),
		PostID:     uuid.UUID(reply.PostID.Bytes).String(),
		Status:     string(reply.Status),
		LikesCount: reply.LikesCount,
	}
	if reply.ParentID.Valid {
		res.ParentID = new(uuid.UUID(reply.ParentID.Bytes).String())
	}
	if reply.CreatedAt.Valid {
		res.CreatedAt = reply.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	if reply.UpdatedAt.Valid {
		res.UpdatedAt = reply.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}
	return res
}

func commentCursor(createdAt pgtype.Timestamp, id pgtype.UUID) string {
	return utils.FormatCursor(createdAt.Time, id.Bytes)
}
