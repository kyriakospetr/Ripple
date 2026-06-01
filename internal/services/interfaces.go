// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/dto"
	"context"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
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
	StatObject(ctx context.Context, objectKey string) (minio.ObjectInfo, error)
	GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, objectKey string) error
	IsObjectNotFound(err error) bool
}

// PostServiceInterface defines post operations used by handlers.
type PostServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error)
	ListPublished(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error)
	CreatePostImageUploadURL(ctx context.Context, userID uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error)
}

// PostLikeServiceInterface defines post-like operations used by handlers.
type PostLikeServiceInterface interface {
	Create(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
	CountByPostId(ctx context.Context, req dto.PostLikeRequest) (int64, error)
	Delete(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error
}
