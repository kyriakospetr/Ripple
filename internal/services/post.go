// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"Ripple/internal/utils"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	postUploadURLTTL      = 10 * time.Minute
	maxPostImageSizeBytes = 8 * 1024 * 1024
	defaultPostLimit      = int32(20)
	maxPostLimit          = int32(50)
)

// PostService handles post business operations.
type PostService struct {
	r              repository.PostRepositoryInterface
	storageService StorageServiceInterface
}

// NewPostService creates a PostService with its dependencies.
func NewPostService(r repository.PostRepositoryInterface, storageService StorageServiceInterface) *PostService {
	return &PostService{
		r:              r,
		storageService: storageService,
	}
}

// Create creates a post for an active user.
func (s *PostService) Create(ctx context.Context, userID uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error) {
	content := normalizeOptionalString(req.Content)
	imageKey := normalizeOptionalString(req.ImageKey)
	if content == nil && imageKey == nil {
		return dto.PostResponse{}, apperrors.NewBadRequest("content or image_key is required")
	}
	if imageKey != nil && !isUserPostImageKey(userID, *imageKey) {
		return dto.PostResponse{}, apperrors.NewBadRequest("invalid image_key")
	}
	if imageKey != nil {
		if err := s.validatePostImageUpload(ctx, *imageKey); err != nil {
			return dto.PostResponse{}, err
		}
	}

	post, err := s.r.Create(ctx, &db.CreatePostParams{
		CreatorID: pgtype.UUID{Bytes: userID, Valid: true},
		Content:   optionalText(content),
		ImageKey:  optionalText(imageKey),
	})
	if err != nil {
		return dto.PostResponse{}, err
	}

	return s.toPostResponse(&post), nil
}

// ListPublished returns published posts in feed order.
func (s *PostService) ListPublished(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error) {
	params, err := getPublishedPostsParams(req)
	if err != nil {
		return dto.PostFeedResponse{}, err
	}

	posts, err := s.r.ListPublished(ctx, &params)
	if err != nil {
		return dto.PostFeedResponse{}, err
	}

	limit := int(reqLimit(req.Limit))
	hasNext := len(posts) > limit
	if hasNext {
		posts = posts[:limit]
	}

	res := dto.PostFeedResponse{
		Posts: make([]dto.PostResponse, 0, len(posts)),
	}
	for i := range posts {
		res.Posts = append(res.Posts, s.toPostResponse(&posts[i]))
	}
	if hasNext && len(posts) > 0 {
		res.NextCursor = postCursor(&posts[len(posts)-1])
	}
	return res, nil
}

// CreatePostImageUploadURL returns a temporary URL for uploading a post image.
func (s *PostService) CreatePostImageUploadURL(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error) {
	ext, err := utils.ImageExtension(req.ContentType)
	if err != nil {
		return dto.PostImageUploadURLResponse{}, err
	}

	imageKey := fmt.Sprintf("posts/%s/%s%s", userID.String(), uuid.NewString(), ext)
	uploadURL, err := s.storageService.PresignedPutURL(ctx, imageKey, postUploadURLTTL)
	if err != nil {
		return dto.PostImageUploadURLResponse{}, err
	}

	return dto.PostImageUploadURLResponse{
		UploadURL: uploadURL,
		ImageKey:  imageKey,
	}, nil
}

func (s *PostService) validatePostImageUpload(ctx context.Context, imageKey string) error {
	info, err := s.storageService.StatObject(ctx, imageKey)
	if err != nil {
		if s.storageService.IsObjectNotFound(err) {
			return apperrors.NewBadRequest("post image upload not found")
		}
		return err
	}

	if info.Size > maxPostImageSizeBytes {
		if deleteErr := s.storageService.DeleteObject(ctx, imageKey); deleteErr != nil {
			return deleteErr
		}
		return apperrors.NewBadRequest("post image must be 8MB or smaller")
	}

	expectedFormat, err := utils.ImageFormat(info.ContentType)
	if err != nil {
		return s.deleteRejectedPostImage(ctx, imageKey, err)
	}

	object, err := s.storageService.GetObject(ctx, imageKey)
	if err != nil {
		if s.storageService.IsObjectNotFound(err) {
			return apperrors.NewBadRequest("post image upload not found")
		}
		return err
	}

	validateErr := utils.ValidateImageBytes(object, expectedFormat)
	if closeErr := object.Close(); closeErr != nil {
		return closeErr
	}
	if validateErr != nil {
		return s.deleteRejectedPostImage(ctx, imageKey, validateErr)
	}

	return nil
}

func (s *PostService) deleteRejectedPostImage(ctx context.Context, imageKey string, reason error) error {
	if err := s.storageService.DeleteObject(ctx, imageKey); err != nil {
		return err
	}
	return reason
}

func (s *PostService) toPostResponse(post *db.Post) dto.PostResponse {
	res := dto.PostResponse{
		ID:        uuid.UUID(post.ID.Bytes).String(),
		CreatorID: uuid.UUID(post.CreatorID.Bytes).String(),
	}
	if post.ImageKey.Valid {
		res.ImageKey = post.ImageKey.String
		res.ImageURL = s.storageService.PublicObjectURL(post.ImageKey.String)
	}
	if post.Content.Valid {
		res.Content = post.Content.String
	}
	if post.CreatedAt.Valid {
		res.CreatedAt = post.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	return res
}

func getPublishedPostsParams(req dto.ListPostsRequest) (db.GetPublishedPostsParams, error) {
	limit := reqLimit(req.Limit)
	params := db.GetPublishedPostsParams{
		Limit: limit + 1,
	}
	if req.Cursor == "" {
		return params, nil
	}

	createdAt, id, err := parsePostCursor(req.Cursor)
	if err != nil {
		return db.GetPublishedPostsParams{}, err
	}
	params.CursorCreatedAt = pgtype.Timestamp{Time: createdAt, Valid: true}
	params.CursorID = pgtype.UUID{Bytes: id, Valid: true}
	return params, nil
}

func reqLimit(limit int32) int32 {
	if limit <= 0 {
		return defaultPostLimit
	}
	if limit > maxPostLimit {
		return maxPostLimit
	}
	return limit
}

func parsePostCursor(cursor string) (time.Time, uuid.UUID, error) {
	parts := strings.Split(cursor, "|")
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}

	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, apperrors.NewBadRequest("invalid cursor")
	}
	return createdAt, id, nil
}

func postCursor(post *db.Post) string {
	return fmt.Sprintf("%s|%s", post.CreatedAt.Time.UTC().Format(time.RFC3339Nano), uuid.UUID(post.ID.Bytes).String())
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func isUserPostImageKey(userID uuid.UUID, imageKey string) bool {
	return strings.HasPrefix(imageKey, "posts/"+userID.String()+"/")
}
