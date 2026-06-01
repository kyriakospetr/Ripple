package handlers

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	"Ripple/internal/testutil"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostLikeHandler_Create(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	postID := uuid.New()
	var receivedUserID uuid.UUID
	var receivedReq dto.PostLikeRequest

	postLikeService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.PostLikeRequest) error {
		receivedUserID = id
		receivedReq = req
		return nil
	}

	router.POST("/post-likes", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/post-likes", dto.PostLikeRequest{
		PostID: postID,
	})

	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Equal(t, userID, receivedUserID)
	assert.Equal(t, postID, receivedReq.PostID)
}

func TestPostLikeHandler_Create_PostNotFound(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	postLikeService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.PostLikeRequest) error {
		return apperrors.NewNotFound("not found")
	}

	router.POST("/post-likes", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/post-likes", dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error":"not found"}`, rec.Body.String())
}

func TestPostLikeHandler_CountPostById(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()
	postID := uuid.New()
	var receivedReq dto.PostLikeRequest

	postLikeService.CountByPostIdFn = func(ctx context.Context, req dto.PostLikeRequest) (int64, error) {
		receivedReq = req
		return 7, nil
	}

	router.POST("/post-likes/count", handler.CountPostById)

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/post-likes/count", dto.PostLikeRequest{
		PostID: postID,
	})

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, postID, receivedReq.PostID)

	var body dto.PostLikeCountResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, int64(7), body.LikesCount)
}

func TestPostLikeHandler_CountPostById_PostNotFound(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()

	postLikeService.CountByPostIdFn = func(ctx context.Context, req dto.PostLikeRequest) (int64, error) {
		return 0, apperrors.NewNotFound("not found")
	}

	router.POST("/post-likes/count", handler.CountPostById)

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/post-likes/count", dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error":"not found"}`, rec.Body.String())
}

func TestPostLikeHandler_Delete(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	postID := uuid.New()
	var receivedUserID uuid.UUID
	var receivedReq dto.PostLikeRequest

	postLikeService.DeleteFn = func(ctx context.Context, id uuid.UUID, req dto.PostLikeRequest) error {
		receivedUserID = id
		receivedReq = req
		return nil
	}

	router.DELETE("/post-likes", withUserID(userID, handler.Delete))

	rec := testutil.PerformJSONRequest(t, router, http.MethodDelete, "/post-likes", dto.PostLikeRequest{
		PostID: postID,
	})

	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Equal(t, userID, receivedUserID)
	assert.Equal(t, postID, receivedReq.PostID)
}

func TestPostLikeHandler_Delete_PostNotFound(t *testing.T) {
	postLikeService := testutil.NewFakePostLikeService()
	handler := NewPostLikeHandler(postLikeService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	postLikeService.DeleteFn = func(ctx context.Context, id uuid.UUID, req dto.PostLikeRequest) error {
		return apperrors.NewNotFound("not found")
	}

	router.DELETE("/post-likes", withUserID(userID, handler.Delete))

	rec := testutil.PerformJSONRequest(t, router, http.MethodDelete, "/post-likes", dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error":"not found"}`, rec.Body.String())
}
