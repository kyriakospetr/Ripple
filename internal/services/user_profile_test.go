package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/testutil"
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserProfileService_Create(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	req := testutil.ValidUserProfileBioRequest()
	userProfileRepo := testutil.NewFakeUserProfileRepository()
	storageService := testutil.NewFakeStorageService()
	userProfileService := NewUserProfileService(userProfileRepo, storageService)

	var createdUserProfile *db.CreateActiveUserProfileParams
	userProfileRepo.CreateFn = func(ctx context.Context, arg *db.CreateActiveUserProfileParams) (db.UserProfile, error) {
		createdUserProfile = arg
		return testutil.UserProfileFromCreateParams(arg), nil
	}

	res, err := userProfileService.Create(ctx, userID, &req)

	require.NoError(t, err)
	require.NotNil(t, createdUserProfile)
	assert.Equal(t, userID, uuid.UUID(createdUserProfile.UserID.Bytes))
	assert.Equal(t, req.Bio, createdUserProfile.Bio.String)
	assert.Equal(t, userID.String(), res.UserID)
	assert.Equal(t, req.Bio, res.Bio)
}

func TestUserProfileService_Get(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	avatarKey := "avatars/" + userID.String() + "/avatar.png"
	userProfileRepo := testutil.NewFakeUserProfileRepository()
	storageService := testutil.NewFakeStorageService()
	userProfileService := NewUserProfileService(userProfileRepo, storageService)

	userProfileRepo.GetByActiveUserIDFn = func(ctx context.Context, gotUserID uuid.UUID) (db.UserProfile, error) {
		profile := testutil.TestUserProfile()
		profile.UserID = pgtype.UUID{Bytes: gotUserID, Valid: true}
		profile.AvatarKey = pgtype.Text{String: avatarKey, Valid: true}
		return profile, nil
	}

	res, err := userProfileService.Get(ctx, userID)

	require.NoError(t, err)
	assert.Equal(t, userID.String(), res.UserID)
	assert.Equal(t, avatarKey, res.AvatarKey)
	assert.Equal(t, "https://storage.test/ripple-test/"+avatarKey, res.AvatarURL)
	assert.Equal(t, "hello ripple", res.Bio)
}

func TestUserProfileService_CreateAvatarUploadURL(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	userProfileRepo := testutil.NewFakeUserProfileRepository()
	storageService := testutil.NewFakeStorageService()
	userProfileService := NewUserProfileService(userProfileRepo, storageService)

	res, err := userProfileService.CreateAvatarUploadURL(ctx, userID, &dto.AvatarUploadURLRequest{
		ContentType: "image/png",
	})

	require.NoError(t, err)
	assert.Contains(t, res.AvatarKey, "avatars/"+userID.String()+"/")
	assert.Contains(t, res.AvatarKey, ".png")
	assert.Equal(t, storageService.LastPresignedKey, res.AvatarKey)
	assert.Equal(t, "https://storage.test/upload/"+res.AvatarKey, res.UploadURL)
}

func TestUserProfileService_UpdateRejectsAvatarKeyForAnotherUser(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	otherUserID := uuid.New()
	userProfileRepo := testutil.NewFakeUserProfileRepository()
	storageService := testutil.NewFakeStorageService()
	userProfileService := NewUserProfileService(userProfileRepo, storageService)

	_, err := userProfileService.Update(ctx, userID, &dto.UpdateUserProfileRequest{
		AvatarKey: testutil.Ptr("avatars/" + otherUserID.String() + "/avatar.png"),
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "invalid avatar_key", appErr.Message)
}

func TestUserProfileService_UpdateValidatesNewAvatarAndDeletesOldAvatar(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	oldAvatarKey := "avatars/" + userID.String() + "/old.png"
	newAvatarKey := "avatars/" + userID.String() + "/new.png"
	bio := "updated bio"
	userProfileRepo := testutil.NewFakeUserProfileRepository()
	storageService := testutil.NewFakeStorageService()
	userProfileService := NewUserProfileService(userProfileRepo, storageService)

	storageService.PutObject(newAvatarKey, testutil.FakeStorageObject{
		Body:        pngBytes(t),
		ContentType: "image/png",
	})
	userProfileRepo.GetByActiveUserIDFn = func(ctx context.Context, gotUserID uuid.UUID) (db.UserProfile, error) {
		profile := testutil.TestUserProfile()
		profile.UserID = pgtype.UUID{Bytes: gotUserID, Valid: true}
		profile.AvatarKey = pgtype.Text{String: oldAvatarKey, Valid: true}
		return profile, nil
	}

	res, err := userProfileService.Update(ctx, userID, &dto.UpdateUserProfileRequest{
		Bio:       &bio,
		AvatarKey: &newAvatarKey,
	})

	require.NoError(t, err)
	assert.Equal(t, newAvatarKey, res.AvatarKey)
	assert.Equal(t, bio, res.Bio)
	assert.Equal(t, newAvatarKey, storageService.LastStatObjectKey)
	assert.Equal(t, newAvatarKey, storageService.LastGetObjectKey)
	assert.Equal(t, oldAvatarKey, storageService.LastDeletedKey)
}

func pngBytes(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}
