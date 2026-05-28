// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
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
	storageCfg     *config.StorageConfig
}

// NewUserProfileService creates a UserProfileService with its dependencies.
func NewUserProfileService(userRepo repository.UserProfileRepositoryInterface, storageService StorageServiceInterface, storageCfg *config.StorageConfig) *UserProfileService {
	return &UserProfileService{
		r:              userRepo,
		storageService: storageService,
		storageCfg:     storageCfg,
	}
}

// Create creates profile data for an active user.
func (s *UserProfileService) Create(ctx context.Context, userID uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error) {
	profile, err := s.r.Create(ctx, &db.CreateActiveUserProfileParams{
		ID:  pgtype.UUID{Bytes: userID, Valid: true},
		Bio: optionalText(&req.Bio),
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
	if req.AvatarKey != nil && !isUserAvatarKey(userID, *req.AvatarKey) {
		return dto.UserProfileResponse{}, apperrors.NewBadRequest("invalid avatar_key")
	}
	if req.AvatarKey != nil {
		if err := s.validateAvatarUpload(ctx, *req.AvatarKey); err != nil {
			return dto.UserProfileResponse{}, err
		}
	}

	oldProfile, err := s.r.GetByActiveUserID(ctx, userID)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return dto.UserProfileResponse{}, err
	}

	profile, err := s.r.UpdateByActiveUserId(ctx, &db.UpdateActiveUserProfileParams{
		UserID:    pgtype.UUID{Bytes: userID, Valid: true},
		AvatarKey: optionalText(req.AvatarKey),
		Bio:       optionalText(req.Bio),
	})
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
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
	ext, err := avatarExtension(req.ContentType)
	if err != nil {
		return dto.AvatarUploadURLResponse{}, err
	}

	avatarKey := fmt.Sprintf("avatars/%s/%s%s", userID.String(), uuid.NewString(), ext)
	uploadURL, err := s.storageService.PresignedPutURL(ctx, s.storageCfg.Bucket, avatarKey, avatarUploadURLTTL)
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
		res.AvatarURL = s.publicObjectURL(profile.AvatarKey.String)
	}
	if profile.Bio.Valid {
		res.Bio = profile.Bio.String
	}
	return res
}

func (s *UserProfileService) createFromUpdate(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error) {
	profile, err := s.r.Create(ctx, &db.CreateActiveUserProfileParams{
		ID:        pgtype.UUID{Bytes: userID, Valid: true},
		AvatarKey: optionalText(req.AvatarKey),
		Bio:       optionalText(req.Bio),
	})
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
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
	return s.storageService.DeleteObject(ctx, s.storageCfg.Bucket, oldProfile.AvatarKey.String)
}

func (s *UserProfileService) validateAvatarUpload(ctx context.Context, avatarKey string) error {
	info, err := s.storageService.StatObject(ctx, s.storageCfg.Bucket, avatarKey)
	if err != nil {
		if s.storageService.IsObjectNotFound(err) {
			return apperrors.NewBadRequest("avatar upload not found")
		}
		return err
	}

	if info.Size > maxAvatarSizeBytes {
		if deleteErr := s.storageService.DeleteObject(ctx, s.storageCfg.Bucket, avatarKey); deleteErr != nil {
			return deleteErr
		}
		return apperrors.NewBadRequest("avatar image must be 5MB or smaller")
	}

	contentType := strings.ToLower(strings.TrimSpace(info.ContentType))
	expectedFormat, err := avatarImageFormat(contentType)
	if err != nil {
		return s.deleteRejectedAvatar(ctx, avatarKey, err)
	}
	if err := s.validateAvatarImageBytes(ctx, avatarKey, expectedFormat); err != nil {
		return s.deleteRejectedAvatar(ctx, avatarKey, err)
	}

	return nil
}

func (s *UserProfileService) validateAvatarImageBytes(ctx context.Context, avatarKey, expectedFormat string) error {
	object, err := s.storageService.GetObject(ctx, s.storageCfg.Bucket, avatarKey)
	if err != nil {
		if s.storageService.IsObjectNotFound(err) {
			return apperrors.NewBadRequest("avatar upload not found")
		}
		return err
	}

	_, format, decodeErr := image.DecodeConfig(object)
	if closeErr := object.Close(); closeErr != nil {
		return closeErr
	}
	if decodeErr != nil {
		return apperrors.NewBadRequest("avatar upload must be a valid JPEG or PNG image")
	}
	if format != expectedFormat {
		return apperrors.NewBadRequest("avatar image format does not match content_type")
	}

	return nil
}

func (s *UserProfileService) deleteRejectedAvatar(ctx context.Context, avatarKey string, reason error) error {
	if err := s.storageService.DeleteObject(ctx, s.storageCfg.Bucket, avatarKey); err != nil {
		return err
	}
	return reason
}

func (s *UserProfileService) publicObjectURL(objectKey string) string {
	if s.storageCfg.PublicEndpoint == "" || s.storageCfg.Bucket == "" || objectKey == "" {
		return ""
	}

	scheme := "http"
	if s.storageCfg.UseSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, strings.TrimRight(s.storageCfg.PublicEndpoint, "/"), s.storageCfg.Bucket, strings.TrimLeft(objectKey, "/"))
}

func optionalText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func avatarExtension(contentType string) (string, error) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported avatar content_type")
	}
}

func avatarImageFormat(contentType string) (string, error) {
	switch contentType {
	case "image/jpeg":
		return "jpeg", nil
	case "image/png":
		return "png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported avatar content_type")
	}
}

func isUserAvatarKey(userID uuid.UUID, avatarKey string) bool {
	return strings.HasPrefix(avatarKey, "avatars/"+userID.String()+"/")
}
