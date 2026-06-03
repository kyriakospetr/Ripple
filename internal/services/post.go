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
	content := utils.NormalizeOptionalString(req.Content)
	imageKey := utils.NormalizeOptionalString(req.ImageKey)
	if content == nil && imageKey == nil {
		return dto.PostResponse{}, apperrors.NewBadRequest("content or image_key is required")
	}
	if imageKey != nil && !s.storageService.IsUserObjectKey("posts", userID, *imageKey) {
		return dto.PostResponse{}, apperrors.NewBadRequest("invalid image_key")
	}
	if imageKey != nil {
		if err := s.validatePostImageUpload(ctx, *imageKey); err != nil {
			return dto.PostResponse{}, err
		}
	}

	post, err := s.r.Create(ctx, &db.CreatePostParams{
		CreatorID: pgtype.UUID{Bytes: userID, Valid: true},
		Content:   utils.OptionalText(content),
		ImageKey:  utils.OptionalText(imageKey),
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

	limit := int(utils.BoundedLimit(req.Limit, defaultPostLimit, maxPostLimit))
	hasNext := len(posts) > limit
	if hasNext {
		posts = posts[:limit]
	}

	res := dto.PostFeedResponse{
		Posts: make([]dto.PostWithDetailsResponse, 0, len(posts)),
	}
	for i := range posts {
		res.Posts = append(res.Posts, s.toPostWithDetailsResponse(&posts[i]))
	}
	if hasNext && len(posts) > 0 {
		res.NextCursor = postCursor(&posts[len(posts)-1])
	}
	return res, nil
}

// CreatePostImageUploadURL returns a temporary URL for uploading a post image.
func (s *PostService) CreatePostImageUploadURL(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error) {
	ext, err := s.storageService.ImageExtension(req.ContentType)
	if err != nil {
		return dto.PostImageUploadURLResponse{}, err
	}

	imageKey := s.storageService.NewUserObjectKey("posts", userID, ext)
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
	return s.storageService.ValidateImageUpload(
		ctx,
		imageKey,
		maxPostImageSizeBytes,
		"post image upload not found",
		"post image must be 8MB or smaller",
	)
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

func (s *PostService) toPostWithDetailsResponse(post *db.GetPublishedPostsRow) dto.PostWithDetailsResponse {
	res := dto.PostWithDetailsResponse{
		ID:            uuid.UUID(post.ID.Bytes).String(),
		CreatorID:     uuid.UUID(post.CreatorID.Bytes).String(),
		LikesCount:    post.LikesCount,
		CommentsCount: post.CommentsCount,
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
	limit := utils.BoundedLimit(req.Limit, defaultPostLimit, maxPostLimit)
	params := db.GetPublishedPostsParams{
		Limit: limit + 1,
	}
	if req.Cursor == "" {
		return params, nil
	}

	createdAt, id, err := utils.ParseCursor(req.Cursor)
	if err != nil {
		return db.GetPublishedPostsParams{}, err
	}
	params.CursorTime = pgtype.Timestamp{Time: createdAt, Valid: true}
	params.CursorID = pgtype.UUID{Bytes: id, Valid: true}
	return params, nil
}

func postCursor(post *db.GetPublishedPostsRow) string {
	return utils.FormatCursor(post.CreatedAt.Time, post.ID.Bytes)
}
