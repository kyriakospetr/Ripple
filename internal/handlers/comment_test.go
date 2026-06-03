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

func TestCommentHandler_Create(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	postID := uuid.NewString()
	var receivedUserID uuid.UUID
	var receivedReq dto.CreateCommentRequest

	commentService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error) {
		receivedUserID = id
		receivedReq = req
		return testutil.CommentResponse(id), nil
	}

	router.POST("/comments", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/comments", dto.CreateCommentRequest{
		Content: "hello ripple",
		PostID:  postID,
	})

	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	assert.Equal(t, "hello ripple", receivedReq.Content)
	assert.Equal(t, postID, receivedReq.PostID)

	var body dto.CommentResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, userID.String(), body.AuthorID)
}

func TestCommentHandler_Create_ServiceError(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	commentService.CreateFn = func(ctx context.Context, id uuid.UUID, req dto.CreateCommentRequest) (dto.CommentResponse, error) {
		return dto.CommentResponse{}, apperrors.NewBadRequest("invalid parent_id")
	}

	router.POST("/comments", withUserID(userID, handler.Create))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/comments", dto.CreateCommentRequest{
		Content:  "hello ripple",
		PostID:   uuid.NewString(),
		ParentID: testutil.Ptr("not-a-uuid"),
	})

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error":"invalid parent_id"}`, rec.Body.String())
}

func TestCommentHandler_Edit(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	commentID := uuid.NewString()
	var receivedUserID uuid.UUID
	var receivedReq dto.UpdateCommentRequest

	commentService.EditFn = func(ctx context.Context, id uuid.UUID, req dto.UpdateCommentRequest) (dto.CommentResponse, error) {
		receivedUserID = id
		receivedReq = req
		return testutil.CommentResponse(id), nil
	}

	router.PATCH("/comments", withUserID(userID, handler.Edit))

	rec := testutil.PerformJSONRequest(t, router, http.MethodPatch, "/comments", dto.UpdateCommentRequest{
		Content: "edited",
		PostID:  commentID,
	})

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	assert.Equal(t, "edited", receivedReq.Content)
	assert.Equal(t, commentID, receivedReq.PostID)
}

func TestCommentHandler_Delete(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	commentID := uuid.NewString()
	var receivedUserID uuid.UUID
	var receivedReq dto.DeleteCommentRequest

	commentService.DeleteFn = func(ctx context.Context, id uuid.UUID, req dto.DeleteCommentRequest) (dto.CommentResponse, error) {
		receivedUserID = id
		receivedReq = req
		return testutil.CommentResponse(id), nil
	}

	router.DELETE("/comments", withUserID(userID, handler.Delete))

	rec := testutil.PerformJSONRequest(t, router, http.MethodDelete, "/comments", dto.DeleteCommentRequest{
		PostID: commentID,
	})

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, userID, receivedUserID)
	assert.Equal(t, commentID, receivedReq.PostID)
}

func TestCommentHandler_ListByPostID(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	postID := uuid.NewString()
	var receivedReq dto.ListCommentsRequest

	commentService.ListByPostIDFn = func(ctx context.Context, req dto.ListCommentsRequest) (dto.CommentListResponse, error) {
		receivedReq = req
		return dto.CommentListResponse{
			Comments:   []dto.CommentWithDetailsResponse{testutil.CommentWithDetailsResponse(uuid.New())},
			NextCursor: "cursor-value",
		}, nil
	}

	router.GET("/comments", handler.ListByPostID)

	rec := testutil.PerformRequest(router, http.MethodGet, "/comments?post_id="+postID+"&limit=10&cursor=abc", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, postID, receivedReq.PostID)
	assert.Equal(t, int32(10), receivedReq.Limit)
	assert.Equal(t, "abc", receivedReq.Cursor)

	var body dto.CommentListResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Comments, 1)
	assert.Equal(t, "cursor-value", body.NextCursor)
}

func TestCommentHandler_ListByPostID_InvalidLimit(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()

	router.GET("/comments", handler.ListByPostID)

	rec := testutil.PerformRequest(router, http.MethodGet, "/comments?post_id="+uuid.NewString()+"&limit=100", nil)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "limit")
}

func TestCommentHandler_ListByParentID(t *testing.T) {
	commentService := testutil.NewFakeCommentService()
	handler := NewCommentHandler(commentService)
	router := testutil.NewHandlerTestRouter()
	parentID := uuid.NewString()
	var receivedReq dto.ListRepliesRequest

	commentService.ListByParentIDFn = func(ctx context.Context, req dto.ListRepliesRequest) (dto.ReplyListResponse, error) {
		receivedReq = req
		return dto.ReplyListResponse{
			Replies:    []dto.CommentWithDetailsResponse{testutil.CommentWithDetailsResponse(uuid.New())},
			NextCursor: "cursor-value",
		}, nil
	}

	router.GET("/comments/replies", handler.ListByParentID)

	rec := testutil.PerformRequest(router, http.MethodGet, "/comments/replies?parent_id="+parentID+"&limit=10&cursor=abc", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, parentID, receivedReq.ParentID)
	assert.Equal(t, int32(10), receivedReq.Limit)
	assert.Equal(t, "abc", receivedReq.Cursor)

	var body dto.ReplyListResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Replies, 1)
	assert.Equal(t, "cursor-value", body.NextCursor)
}
