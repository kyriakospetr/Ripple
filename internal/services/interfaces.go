// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/dto"
	"context"
	"time"

	"github.com/google/uuid"
)

// AuthServiceInterface defines the public contract for auth-related business operations.
type AuthServiceInterface interface {
	SignUp(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error)
	SignIn(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error)
	SignOut(ctx context.Context, refreshToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (dto.AuthResponse, error)
}

// UserServiceInterface defines user-related business operations used by handlers.
type UserServiceInterface interface {
	Me(ctx context.Context, userId uuid.UUID) (dto.UserResponse, error)
}

// UserProfileServiceInterface defines profile operations used by handlers.
type UserProfileServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error)
	Get(ctx context.Context, userID uuid.UUID) (dto.UserProfileResponse, error)
	Update(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error)
	CreateAvatarUploadURL(ctx context.Context, userID uuid.UUID, req *dto.AvatarUploadURLRequest) (dto.AvatarUploadURLResponse, error)
}

// StorageServiceInterface defines object storage operations used by services.
type StorageServiceInterface interface {
	PresignedPutURL(ctx context.Context, objectKey string, expires time.Duration) (string, error)
	PublicObjectURL(objectKey string) string
	DeleteObject(ctx context.Context, objectKey string) error
	ValidateImageUpload(ctx context.Context, objectKey string, maxSizeBytes int64, notFoundMessage, tooLargeMessage string) error
	ImageExtension(contentType string) (string, error)
	NewUserObjectKey(collection string, userID uuid.UUID, ext string) string
	IsUserObjectKey(collection string, userID uuid.UUID, objectKey string) bool
}

// PostServiceInterface defines post operations used by handlers.
type PostServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error)
	ListPublished(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error)
	CreatePostImageUploadURL(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error)
}

// CommentServiceInterface defines comment operations used by handlers.
type CommentServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error)
	Edit(ctx context.Context, userID uuid.UUID, req dto.UpdateCommentRequest) (dto.CommentResponse, error)
	Delete(ctx context.Context, userID uuid.UUID, req dto.DeleteCommentRequest) (dto.CommentResponse, error)
	ListByPostID(ctx context.Context, req dto.ListCommentsRequest) (dto.CommentListResponse, error)
	ListByParentID(ctx context.Context, req dto.ListRepliesRequest) (dto.ReplyListResponse, error)
}

// PostLikeServiceInterface defines post-like operations used by handlers.
type PostLikeServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
	CountByPostId(ctx context.Context, req dto.PostLikeRequest) (int64, error)
	Delete(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
}
