package handlers

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	"Ripple/internal/testutil"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserProfileHandler_Create(t *testing.T) {
	profileService := testutil.NewFakeUserProfileService()
	handler := NewUserProfileHandler(profileService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	reqBody := testutil.ValidUserProfileBioRequest()
	var receivedUserID uuid.UUID
	var receivedReq *dto.UserBioRequest

	profileService.CreateFn = func(ctx context.Context, id uuid.UUID, req *dto.UserBioRequest) (dto.UserProfileResponse, error) {
		receivedUserID = id
		receivedReq = req
		return testutil.UserProfileResponse(id), nil
	}

	router.POST("/profile", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/profile", reqBody)

	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	require.NotNil(t, receivedReq)
	assert.Equal(t, reqBody.Bio, receivedReq.Bio)

	var body dto.UserProfileResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, userID.String(), body.UserID)
}

func TestUserProfileHandler_Get(t *testing.T) {
	profileService := testutil.NewFakeUserProfileService()
	handler := NewUserProfileHandler(profileService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	var receivedUserID uuid.UUID

	profileService.GetFn = func(ctx context.Context, id uuid.UUID) (dto.UserProfileResponse, error) {
		receivedUserID = id
		return testutil.UserProfileResponse(id), nil
	}

	router.GET("/profile", withUserID(userID, handler.Get))

	rec := testutil.PerformRequest(router, http.MethodGet, "/profile", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, userID, receivedUserID)

	var body dto.UserProfileResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "hello ripple", body.Bio)
}

func TestUserProfileHandler_Update_ServiceError(t *testing.T) {
	profileService := testutil.NewFakeUserProfileService()
	handler := NewUserProfileHandler(profileService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	profileService.UpdateFn = func(ctx context.Context, id uuid.UUID, req *dto.UpdateUserProfileRequest) (dto.UserProfileResponse, error) {
		return dto.UserProfileResponse{}, apperrors.NewBadRequest("invalid avatar_key")
	}

	router.PATCH("/profile", withUserID(userID, handler.Update))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPatch, "/profile", gin.H{
		"avatar_key": "avatars/other/avatar.png",
	})

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error":"invalid avatar_key"}`, rec.Body.String())
}

func TestUserProfileHandler_CreateAvatarUploadURL(t *testing.T) {
	profileService := testutil.NewFakeUserProfileService()
	handler := NewUserProfileHandler(profileService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	var receivedReq *dto.AvatarUploadURLRequest

	profileService.CreateAvatarUploadURLFn = func(ctx context.Context, id uuid.UUID, req *dto.AvatarUploadURLRequest) (dto.AvatarUploadURLResponse, error) {
		receivedReq = req
		return dto.AvatarUploadURLResponse{
			UploadURL: "https://storage.test/upload/avatar.png",
			AvatarKey: "avatars/" + id.String() + "/avatar.png",
		}, nil
	}

	router.POST("/profile/avatar/upload-url", withUserID(userID, handler.CreateAvatarUploadURL))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/profile/avatar/upload-url", dto.AvatarUploadURLRequest{
		ContentType: "image/png",
	})

	require.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, receivedReq)
	assert.Equal(t, "image/png", receivedReq.ContentType)
	assert.Contains(t, rec.Body.String(), "avatars/"+userID.String()+"/avatar.png")
}

func withUserID(userID uuid.UUID, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID.String())
		handler(c)
	}
}
