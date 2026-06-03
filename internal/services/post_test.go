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
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostService_CreateTextOnly(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	var createdPost *db.CreatePostParams
	postRepo.CreateFn = func(ctx context.Context, arg *db.CreatePostParams) (db.Post, error) {
		createdPost = arg
		return testutil.PostFromCreateParams(arg), nil
	}

	res, err := postService.Create(ctx, userID, dto.CreatePostRequest{
		Content: testutil.Ptr("  hello ripple  "),
	})

	require.NoError(t, err)
	require.NotNil(t, createdPost)
	assert.Equal(t, userID, uuid.UUID(createdPost.CreatorID.Bytes))
	assert.Equal(t, "hello ripple", createdPost.Content.String)
	assert.False(t, createdPost.ImageKey.Valid)
	assert.Equal(t, "hello ripple", res.Content)
	assert.Empty(t, res.ImageKey)
}

func TestPostService_CreateRejectsEmptyPost(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	_, err := postService.Create(ctx, userID, dto.CreatePostRequest{
		Content: testutil.Ptr("   "),
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "content or image_key is required", appErr.Message)
}

func TestPostService_CreateRejectsImageKeyForAnotherUser(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	otherUserID := uuid.New()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	_, err := postService.Create(ctx, userID, dto.CreatePostRequest{
		ImageKey: new("posts/" + otherUserID.String() + "/image.png"),
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "invalid image_key", appErr.Message)
}

func TestPostService_CreateWithImageValidatesUpload(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	imageKey := "posts/" + userID.String() + "/image.png"
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	storageService.PutObject(imageKey, testutil.FakeStorageObject{
		Body:        postPNGBytes(t),
		ContentType: "image/png",
	})

	var createdPost *db.CreatePostParams
	postRepo.CreateFn = func(ctx context.Context, arg *db.CreatePostParams) (db.Post, error) {
		createdPost = arg
		return testutil.PostFromCreateParams(arg), nil
	}

	res, err := postService.Create(ctx, userID, dto.CreatePostRequest{
		Content:  testutil.Ptr("image post"),
		ImageKey: &imageKey,
	})

	require.NoError(t, err)
	require.NotNil(t, createdPost)
	assert.Equal(t, imageKey, createdPost.ImageKey.String)
	assert.Equal(t, imageKey, storageService.LastStatObjectKey)
	assert.Equal(t, imageKey, storageService.LastGetObjectKey)
	assert.Equal(t, imageKey, res.ImageKey)
	assert.Equal(t, "https://storage.test/ripple-test/"+imageKey, res.ImageURL)
}

func TestPostService_CreateDeletesRejectedImage(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	imageKey := "posts/" + userID.String() + "/image.png"
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	storageService.PutObject(imageKey, testutil.FakeStorageObject{
		Body:        []byte("not an image"),
		ContentType: "image/png",
	})

	_, err := postService.Create(ctx, userID, dto.CreatePostRequest{
		ImageKey: &imageKey,
	})

	require.Error(t, err)
	assert.Equal(t, imageKey, storageService.LastDeletedKey)
}

func TestPostService_CreatePostImageUploadURL(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)

	res, err := postService.CreatePostImageUploadURL(ctx, userID, &dto.PostImageUploadURLRequest{
		ContentType: "image/jpeg",
	})

	require.NoError(t, err)
	assert.Contains(t, res.ImageKey, "posts/"+userID.String()+"/")
	assert.Contains(t, res.ImageKey, ".jpg")
	assert.Equal(t, storageService.LastPresignedKey, res.ImageKey)
	assert.Equal(t, "https://storage.test/upload/"+res.ImageKey, res.UploadURL)
}

func TestPostService_ListPublishedReturnsNextCursor(t *testing.T) {
	ctx := context.Background()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)
	posts := []db.GetPublishedPostsRow{
		testPostAt(t, "00000000-0000-0000-0000-000000000001", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)),
		testPostAt(t, "00000000-0000-0000-0000-000000000002", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)),
	}

	var listParams *db.GetPublishedPostsParams
	postRepo.ListPublishedFn = func(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.GetPublishedPostsRow, error) {
		listParams = arg
		return posts, nil
	}

	res, err := postService.ListPublished(ctx, dto.ListPostsRequest{Limit: 1})

	require.NoError(t, err)
	require.NotNil(t, listParams)
	assert.Equal(t, int32(2), listParams.Limit)
	require.Len(t, res.Posts, 1)
	assert.Equal(t, uuid.UUID(posts[0].ID.Bytes).String(), res.Posts[0].ID)
	assert.Equal(t, postCursor(&posts[0]), res.NextCursor)
}

func TestPostService_ListPublishedUsesCursor(t *testing.T) {
	ctx := context.Background()
	postRepo := testutil.NewFakePostRepository()
	storageService := testutil.NewFakeStorageService()
	postService := NewPostService(postRepo, storageService)
	cursorPost := testPostAt(t, "00000000-0000-0000-0000-000000000001", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC))

	var listParams *db.GetPublishedPostsParams
	postRepo.ListPublishedFn = func(ctx context.Context, arg *db.GetPublishedPostsParams) ([]db.GetPublishedPostsRow, error) {
		listParams = arg
		return []db.GetPublishedPostsRow{}, nil
	}

	_, err := postService.ListPublished(ctx, dto.ListPostsRequest{
		Cursor: postCursor(&cursorPost),
	})

	require.NoError(t, err)
	require.NotNil(t, listParams)
	assert.True(t, listParams.CursorTime.Valid)
	assert.True(t, listParams.CursorID.Valid)
	assert.Equal(t, cursorPost.CreatedAt.Time, listParams.CursorTime.Time)
	assert.Equal(t, uuid.UUID(cursorPost.ID.Bytes), uuid.UUID(listParams.CursorID.Bytes))
	assert.Equal(t, defaultPostLimit+1, listParams.Limit)
}

func testPostAt(t *testing.T, id string, createdAt time.Time) db.GetPublishedPostsRow {
	t.Helper()

	post := testutil.TestPostWithDetails()
	post.ID = pgtype.UUID{Bytes: uuid.MustParse(id), Valid: true}
	post.CreatedAt = pgtype.Timestamp{Time: createdAt, Valid: true}
	return post
}

func postPNGBytes(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{G: 255, A: 255})

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}
