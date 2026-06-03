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
	avatarUploadURLTTL = 15 * time.Minute
	maxAvatarSizeBytes = 5 * 1024 * 1024
)

// UserProfileService handles user profile facing business operations.
type UserProfileService struct {
	r              repository.UserProfileRepositoryInterface
	storageService StorageServiceInterface
}

// NewUserProfileService creates a UserProfileService with its dependencies.
func NewUserProfileService(userRepo repository.UserProfileRepositoryInterface, storageService StorageServiceInterface) *UserProfileService {
	return &UserProfileService{
		r:              userRepo,
		storageService: storageService,
	}
}

// Create creates profile data for an active user.
func (s *UserProfileService) Create(ctx context.Context, userID uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error) {
	profile, err := s.r.Create(ctx, &db.CreateActiveUserProfileParams{
		UserID: pgtype.UUID{Bytes: userID, Valid: true},
		Bio:    utils.OptionalText(&req.Bio),
	})
	if err != nil {
		return dto.UserProfileResponse{}, err
	}
	return s.toUserProfileResponse(&profile), nil
}

// Get returns profile data for an active user.
func (s *UserProfileService) Get(ctx context.Context, userID uuid.UUID) (dto.UserProfileResponse, error) {
	profile, err := s.r.GetByActiveUserID(ctx, userID)
	if err != nil {
		return dto.UserProfileResponse{}, err
	}
	return s.toUserProfileResponse(&profile), nil
}

// Update changes profile fields for an active user.
func (s *UserProfileService) Update(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error) {
	if req.AvatarKey != nil && !s.storageService.IsUserObjectKey("avatars", userID, *req.AvatarKey) {
		return dto.UserProfileResponse{}, apperrors.NewBadRequest("invalid avatar_key")
	}
	if req.AvatarKey != nil {
		if err := s.validateAvatarUpload(ctx, *req.AvatarKey); err != nil {
			return dto.UserProfileResponse{}, err
		}
	}

	oldProfile, err := s.r.GetByActiveUserID(ctx, userID)
	if err != nil && !apperrors.IsNotFound(err) {
		return dto.UserProfileResponse{}, err
	}

	profile, err := s.r.UpdateByActiveUserId(ctx, &db.UpdateActiveUserProfileParams{
		UserID:    pgtype.UUID{Bytes: userID, Valid: true},
		AvatarKey: utils.OptionalText(req.AvatarKey),
		Bio:       utils.OptionalText(req.Bio),
	})
	if err != nil {
		if apperrors.IsNotFound(err) {
			return s.createFromUpdate(ctx, userID, req)
		}
		return dto.UserProfileResponse{}, err
	}
	if err := s.deleteOldAvatar(ctx, req.AvatarKey, &oldProfile); err != nil {
		return dto.UserProfileResponse{}, err
	}
	return s.toUserProfileResponse(&profile), nil
}

// CreateAvatarUploadURL returns a temporary URL for uploading an avatar image.
func (s *UserProfileService) CreateAvatarUploadURL(ctx context.Context, userID uuid.UUID, req *dto.AvatarUploadURLRequest) (dto.AvatarUploadURLResponse, error) {
	ext, err := s.storageService.ImageExtension(req.ContentType)
	if err != nil {
		return dto.AvatarUploadURLResponse{}, err
	}

	avatarKey := s.storageService.NewUserObjectKey("avatars", userID, ext)
	uploadURL, err := s.storageService.PresignedPutURL(ctx, avatarKey, avatarUploadURLTTL)
	if err != nil {
		return dto.AvatarUploadURLResponse{}, err
	}

	return dto.AvatarUploadURLResponse{
		UploadURL: uploadURL,
		AvatarKey: avatarKey,
	}, nil
}

func (s *UserProfileService) toUserProfileResponse(profile *db.UserProfile) dto.UserProfileResponse {
	res := dto.UserProfileResponse{
		UserID: uuid.UUID(profile.UserID.Bytes).String(),
	}
	if profile.AvatarKey.Valid {
		res.AvatarKey = profile.AvatarKey.String
		res.AvatarURL = s.storageService.PublicObjectURL(profile.AvatarKey.String)
	}
	if profile.Bio.Valid {
		res.Bio = profile.Bio.String
	}
	return res
}

func (s *UserProfileService) createFromUpdate(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error) {
	profile, err := s.r.Create(ctx, &db.CreateActiveUserProfileParams{
		UserID:    pgtype.UUID{Bytes: userID, Valid: true},
		AvatarKey: utils.OptionalText(req.AvatarKey),
		Bio:       utils.OptionalText(req.Bio),
	})
	if err != nil {
		if apperrors.IsNotFound(err) {
			return dto.UserProfileResponse{}, apperrors.NewNotFound("profile not found")
		}
		return dto.UserProfileResponse{}, err
	}
	return s.toUserProfileResponse(&profile), nil
}

func (s *UserProfileService) deleteOldAvatar(ctx context.Context, newAvatarKey *string, oldProfile *db.UserProfile) error {
	if newAvatarKey == nil || !oldProfile.AvatarKey.Valid || oldProfile.AvatarKey.String == *newAvatarKey {
		return nil
	}
	return s.storageService.DeleteObject(ctx, oldProfile.AvatarKey.String)
}

func (s *UserProfileService) validateAvatarUpload(ctx context.Context, avatarKey string) error {
	return s.storageService.ValidateImageUpload(
		ctx,
		avatarKey,
		maxAvatarSizeBytes,
		"avatar upload not found",
		"avatar image must be 5MB or smaller",
	)
}
