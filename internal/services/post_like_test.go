package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/testutil"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestPostLikeService_Create(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)

	var createdPostLike *db.CreatePostLikeParams
	postLikeRepo.CreateFn = func(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error) {
		createdPostLike = arg
		return testutil.PostLikeParams(arg), nil
	}

	userID := uuid.New()
	postID := uuid.New()
	err := postLikeService.Create(ctx, userID, dto.PostLikeRequest{
		PostID: postID,
	})

	require.NoError(t, err)
	require.NotNil(t, createdPostLike)
	require.Equal(t, userID, uuid.UUID(createdPostLike.UserID.Bytes))
	require.Equal(t, postID, uuid.UUID(createdPostLike.PostID.Bytes))

}

func TestPostLikeService_Create_PostNotFound(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)
	wantErr := apperrors.NewNotFound("not found")

	postLikeRepo.CreateFn = func(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error) {
		return db.PostLike{}, wantErr
	}

	err := postLikeService.Create(ctx, uuid.New(), dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	require.ErrorIs(t, err, wantErr)
}

func TestPostLikeService_Create_Conflict(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)
	wantErr := apperrors.NewConflict("post like already exists")

	postLikeRepo.CreateFn = func(ctx context.Context, arg *db.CreatePostLikeParams) (db.PostLike, error) {
		return db.PostLike{}, wantErr
	}

	err := postLikeService.Create(ctx, uuid.New(), dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	require.ErrorIs(t, err, wantErr)
}

func TestPostLikeService_CountByPostId(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)
	postID := uuid.New()

	var requestedPostID uuid.UUID
	postLikeRepo.CountByPostIdFn = func(ctx context.Context, id uuid.UUID) (int64, error) {
		requestedPostID = id
		return 3, nil
	}

	count, err := postLikeService.CountByPostId(ctx, dto.PostLikeRequest{
		PostID: postID,
	})

	require.NoError(t, err)
	require.Equal(t, postID, requestedPostID)
	require.Equal(t, int64(3), count)
}

func TestPostLikeService_CountByPostId_PostNotFound(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)
	wantErr := apperrors.NewNotFound("not found")

	postLikeRepo.CountByPostIdFn = func(ctx context.Context, postID uuid.UUID) (int64, error) {
		return 0, wantErr
	}

	count, err := postLikeService.CountByPostId(ctx, dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	require.ErrorIs(t, err, wantErr)
	require.Zero(t, count)
}

func TestPostLikeService_Delete(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)

	var deletedPostLike *db.DeletePostLikeParams
	postLikeRepo.DeleteFn = func(ctx context.Context, arg *db.DeletePostLikeParams) error {
		deletedPostLike = arg
		return nil
	}

	userID := uuid.New()
	postID := uuid.New()
	err := postLikeService.Delete(ctx, userID, dto.PostLikeRequest{
		PostID: postID,
	})

	require.NoError(t, err)
	require.NotNil(t, deletedPostLike)
	require.Equal(t, userID, uuid.UUID(deletedPostLike.UserID.Bytes))
	require.Equal(t, postID, uuid.UUID(deletedPostLike.PostID.Bytes))
}

func TestPostLikeService_Delete_PostNotFound(t *testing.T) {
	ctx := context.Background()
	postLikeRepo := testutil.NewFakePostLikeRepository()
	postLikeService := NewPostLikeService(postLikeRepo)
	wantErr := apperrors.NewNotFound("not found")

	postLikeRepo.DeleteFn = func(ctx context.Context, arg *db.DeletePostLikeParams) error {
		return wantErr
	}

	err := postLikeService.Delete(ctx, uuid.New(), dto.PostLikeRequest{
		PostID: uuid.New(),
	})

	require.ErrorIs(t, err, wantErr)
}
