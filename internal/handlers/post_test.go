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

func TestPostHandler_Create(t *testing.T) {
	postService := testutil.NewFakePostService()
	handler := NewPostHandler(postService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	var receivedUserID uuid.UUID
	var receivedReq dto.CreatePostRequest

	postService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error) {
		receivedUserID = id
		receivedReq = req
		return testutil.PostResponse(id), nil
	}

	router.POST("/posts", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/posts", dto.CreatePostRequest{
		Content: testutil.Ptr("hello ripple"),
	})

	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	require.NotNil(t, receivedReq.Content)
	assert.Equal(t, "hello ripple", *receivedReq.Content)

	var body dto.PostResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, userID.String(), body.CreatorID)
}

func TestPostHandler_Create_ServiceError(t *testing.T) {
	postService := testutil.NewFakePostService()
	handler := NewPostHandler(postService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	postService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.CreatePostRequest) (dto.PostResponse, error) {
		return dto.PostResponse{}, apperrors.NewBadRequest("content or image_key is required")
	}

	router.POST("/posts", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/posts", dto.CreatePostRequest{})

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error":"content or image_key is required"}`, rec.Body.String())
}

func TestPostHandler_ListPublished(t *testing.T) {
	postService := testutil.NewFakePostService()
	handler := NewPostHandler(postService)
	router := testutil.NewHandlerTestRouter()
	var receivedReq dto.ListPostsRequest

	postService.ListPublishedFn = func(ctx context.Context, req dto.ListPostsRequest) (dto.PostFeedResponse, error) {
		receivedReq = req
		return dto.PostFeedResponse{
			Posts:      []dto.PostWithDetailsResponse{testutil.PostWithDetailsResponse(uuid.New())},
			NextCursor: "cursor-value",
		}, nil
	}

	router.GET("/posts", handler.ListPublished)

	rec := testutil.PerformRequest(router, http.MethodGet, "/posts?limit=10&cursor=abc", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, int32(10), receivedReq.Limit)
	assert.Equal(t, "abc", receivedReq.Cursor)

	var body dto.PostFeedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Posts, 1)
	assert.Equal(t, "cursor-value", body.NextCursor)
}

func TestPostHandler_ListPublished_InvalidLimit(t *testing.T) {
	postService := testutil.NewFakePostService()
	handler := NewPostHandler(postService)
	router := testutil.NewHandlerTestRouter()

	router.GET("/posts", handler.ListPublished)

	rec := testutil.PerformRequest(router, http.MethodGet, "/posts?limit=100", nil)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "limit")
}

func TestPostHandler_CreateImageUploadURL(t *testing.T) {
	postService := testutil.NewFakePostService()
	handler := NewPostHandler(postService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	var receivedUserID uuid.UUID
	var receivedReq *dto.PostImageUploadURLRequest

	postService.CreatePostImageUploadURLFn = func(ctx context.Context, id uuid.UUID, req *dto.PostImageUploadURLRequest) (dto.PostImageUploadURLResponse, error) {
		receivedUserID = id
		receivedReq = req
		return dto.PostImageUploadURLResponse{
			UploadURL: "https://storage.test/upload/post.png",
			ImageKey:  "posts/" + id.String() + "/post.png",
		}, nil
	}

	router.POST("/posts/image/upload-url", withUserID(userID, handler.CreateImageUploadURL))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/posts/image/upload-url", dto.PostImageUploadURLRequest{
		ContentType: "image/png",
	})

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	require.NotNil(t, receivedReq)
	assert.Equal(t, "image/png", receivedReq.ContentType)
	assert.Contains(t, rec.Body.String(), "posts/"+userID.String()+"/post.png")
}
