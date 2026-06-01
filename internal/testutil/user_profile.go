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

// FakeUserProfileRepository is a configurable user profile repository test double.
type FakeUserProfileRepository struct {
	CreateFn               func(ctx context.Context, arg *db.CreateActiveUserProfileParams) (db.UserProfile, error)
	GetByActiveUserIDFn    func(ctx context.Context, userID uuid.UUID) (db.UserProfile, error)
	UpdateByActiveUserIDFn func(ctx context.Context, arg *db.UpdateActiveUserProfileParams) (db.UserProfile, error)
}

// NewFakeUserProfileRepository returns a fake user profile repository with default successful behavior.
func NewFakeUserProfileRepository() *FakeUserProfileRepository {
	return &FakeUserProfileRepository{}
}

// Create calls CreateFn when set, otherwise returns a profile populated from create params.
func (r *FakeUserProfileRepository) Create(ctx context.Context, arg *db.CreateActiveUserProfileParams) (db.UserProfile, error) {
	if r.CreateFn != nil {
		return r.CreateFn(ctx, arg)
	}
	return UserProfileFromCreateParams(arg), nil
}

// GetByActiveUserID calls GetByActiveUserIDFn when set, otherwise returns TestUserProfile with id.
func (r *FakeUserProfileRepository) GetByActiveUserID(ctx context.Context, userID uuid.UUID) (db.UserProfile, error) {
	if r.GetByActiveUserIDFn != nil {
		return r.GetByActiveUserIDFn(ctx, userID)
	}
	profile := TestUserProfile()
	profile.UserID = pgtype.UUID{Bytes: userID, Valid: true}
	return profile, nil
}

// UpdateByActiveUserId calls UpdateByActiveUserIDFn when set, otherwise returns a profile populated from update params.
func (r *FakeUserProfileRepository) UpdateByActiveUserId(ctx context.Context, arg *db.UpdateActiveUserProfileParams) (db.UserProfile, error) {
	if r.UpdateByActiveUserIDFn != nil {
		return r.UpdateByActiveUserIDFn(ctx, arg)
	}
	return UserProfileFromUpdateParams(arg), nil
}

// UserProfileFromCreateParams returns a profile fixture populated from create params.
func UserProfileFromCreateParams(arg *db.CreateActiveUserProfileParams) db.UserProfile {
	profile := TestUserProfile()
	profile.UserID = arg.UserID
	profile.AvatarKey = arg.AvatarKey
	profile.Bio = arg.Bio
	return profile
}

// UserProfileFromUpdateParams returns a profile fixture populated from update params.
func UserProfileFromUpdateParams(arg *db.UpdateActiveUserProfileParams) db.UserProfile {
	profile := TestUserProfile()
	profile.UserID = arg.UserID
	profile.AvatarKey = arg.AvatarKey
	profile.Bio = arg.Bio
	return profile
}

// ValidUserProfileBioRequest returns a valid user profile bio request fixture.
func ValidUserProfileBioRequest() dto.UserBioRequest {
	return dto.UserBioRequest{
		Bio: "ripple-bio",
	}
}

// TestUserProfile returns a deterministic user profile fixture.
func TestUserProfile() db.UserProfile {
	userID := uuid.New()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	return db.UserProfile{
		UserID:    pgtype.UUID{Bytes: userID, Valid: true},
		AvatarKey: pgtype.Text{String: "avatars/" + userID.String() + "/avatar.png", Valid: true},
		Bio:       pgtype.Text{String: "hello ripple", Valid: true},
		CreatedAt: pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt: pgtype.Timestamp{Time: now, Valid: true},
	}
}

// FakeUserProfileService is a configurable user profile service test double.
type FakeUserProfileService struct {
	CreateFn                func(ctx context.Context, userID uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error)
	GetFn                   func(ctx context.Context, userID uuid.UUID) (dto.UserProfileResponse, error)
	UpdateFn                func(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error)
	CreateAvatarUploadURLFn func(ctx context.Context, userID uuid.UUID, req *dto.AvatarUploadURLRequest) (dto.AvatarUploadURLResponse, error)
}

// NewFakeUserProfileService returns a fake user profile service.
func NewFakeUserProfileService() *FakeUserProfileService {
	return &FakeUserProfileService{}
}

// Create calls CreateFn when set, otherwise returns UserProfileResponse.
func (s *FakeUserProfileService) Create(ctx context.Context, userID uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error) {
	if s.CreateFn != nil {
		return s.CreateFn(ctx, userID, req)
	}
	return UserProfileResponse(userID), nil
}

// Get calls GetFn when set, otherwise returns UserProfileResponse.
func (s *FakeUserProfileService) Get(ctx context.Context, userID uuid.UUID) (dto.UserProfileResponse, error) {
	if s.GetFn != nil {
		return s.GetFn(ctx, userID)
	}
	return UserProfileResponse(userID), nil
}

// Update calls UpdateFn when set, otherwise returns UserProfileResponse.
func (s *FakeUserProfileService) Update(ctx context.Context, userID uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error) {
	if s.UpdateFn != nil {
		return s.UpdateFn(ctx, userID, req)
	}
	return UserProfileResponse(userID), nil
}

// CreateAvatarUploadURL calls CreateAvatarUploadURLFn when set, otherwise returns an upload URL fixture.
func (s *FakeUserProfileService) CreateAvatarUploadURL(ctx context.Context, userID uuid.UUID, req *dto.AvatarUploadURLRequest) (dto.AvatarUploadURLResponse, error) {
	if s.CreateAvatarUploadURLFn != nil {
		return s.CreateAvatarUploadURLFn(ctx, userID, req)
	}
	return dto.AvatarUploadURLResponse{
		UploadURL: "https://storage.test/upload/avatars/" + userID.String() + "/avatar.png",
		AvatarKey: "avatars/" + userID.String() + "/avatar.png",
	}, nil
}

// UserProfileResponse returns a successful user profile response fixture.
func UserProfileResponse(userID uuid.UUID) dto.UserProfileResponse {
	avatarKey := "avatars/" + userID.String() + "/avatar.png"
	return dto.UserProfileResponse{
		UserID:    userID.String(),
		AvatarKey: avatarKey,
		AvatarURL: "https://storage.test/ripple-test/" + avatarKey,
		Bio:       "hello ripple",
	}
}
