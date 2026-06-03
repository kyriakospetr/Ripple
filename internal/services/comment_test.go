package services

import (
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommentService_ListByPostIDReturnsNextCursor(t *testing.T) {
	ctx := context.Background()
	commentRepo := &fakeCommentRepository{}
	commentService := NewCommentService(commentRepo)
	postID := uuid.New()
	comments := []db.GetCommentsByPostIdRow{
		testCommentAt(t, postID, "00000000-0000-0000-0000-000000000001", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)),
		testCommentAt(t, postID, "00000000-0000-0000-0000-000000000002", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)),
	}

	var listParams *db.GetCommentsByPostIdParams
	commentRepo.ListByPostIDFn = func(ctx context.Context, arg *db.GetCommentsByPostIdParams) ([]db.GetCommentsByPostIdRow, error) {
		listParams = arg
		return comments, nil
	}

	res, err := commentService.ListByPostID(ctx, dto.ListCommentsRequest{
		PostID: postID.String(),
		Limit:  1,
	})

	require.NoError(t, err)
	require.NotNil(t, listParams)
	assert.Equal(t, postID, uuid.UUID(listParams.PostID.Bytes))
	assert.Equal(t, int32(2), listParams.Limit)
	require.Len(t, res.Comments, 1)
	assert.Equal(t, uuid.UUID(comments[0].ID.Bytes).String(), res.Comments[0].ID)
	assert.Equal(t, commentCursor(comments[0].CreatedAt, comments[0].ID), res.NextCursor)
}

func TestCommentService_ListByPostIDUsesCursor(t *testing.T) {
	ctx := context.Background()
	commentRepo := &fakeCommentRepository{}
	commentService := NewCommentService(commentRepo)
	postID := uuid.New()
	cursorComment := testCommentAt(t, postID, "00000000-0000-0000-0000-000000000001", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC))

	var listParams *db.GetCommentsByPostIdParams
	commentRepo.ListByPostIDFn = func(ctx context.Context, arg *db.GetCommentsByPostIdParams) ([]db.GetCommentsByPostIdRow, error) {
		listParams = arg
		return []db.GetCommentsByPostIdRow{}, nil
	}

	_, err := commentService.ListByPostID(ctx, dto.ListCommentsRequest{
		PostID: postID.String(),
		Cursor: commentCursor(cursorComment.CreatedAt, cursorComment.ID),
	})

	require.NoError(t, err)
	require.NotNil(t, listParams)
	assert.True(t, listParams.CursorTime.Valid)
	assert.True(t, listParams.CursorID.Valid)
	assert.Equal(t, cursorComment.CreatedAt.Time, listParams.CursorTime.Time)
	assert.Equal(t, uuid.UUID(cursorComment.ID.Bytes), uuid.UUID(listParams.CursorID.Bytes))
	assert.Equal(t, defaultCommentLimit+1, listParams.Limit)
}

func TestCommentService_ListByParentIDReturnsNextCursor(t *testing.T) {
	ctx := context.Background()
	commentRepo := &fakeCommentRepository{}
	commentService := NewCommentService(commentRepo)
	postID := uuid.New()
	parentID := uuid.New()
	replies := []db.GetRepliesByCommentIdRow{
		testReplyAt(t, postID, parentID, "00000000-0000-0000-0000-000000000001", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)),
		testReplyAt(t, postID, parentID, "00000000-0000-0000-0000-000000000002", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)),
	}

	var listParams *db.GetRepliesByCommentIdParams
	commentRepo.ListByParentIDFn = func(ctx context.Context, arg *db.GetRepliesByCommentIdParams) ([]db.GetRepliesByCommentIdRow, error) {
		listParams = arg
		return replies, nil
	}

	res, err := commentService.ListByParentID(ctx, dto.ListRepliesRequest{
		ParentID: parentID.String(),
		Limit:    1,
	})

	require.NoError(t, err)
	require.NotNil(t, listParams)
	assert.Equal(t, parentID, uuid.UUID(listParams.ParentID.Bytes))
	assert.Equal(t, int32(2), listParams.Limit)
	require.Len(t, res.Replies, 1)
	assert.Equal(t, uuid.UUID(replies[0].ID.Bytes).String(), res.Replies[0].ID)
	assert.Equal(t, commentCursor(replies[0].CreatedAt, replies[0].ID), res.NextCursor)
}

type fakeCommentRepository struct {
	CreateFn         func(ctx context.Context, arg *db.CreateCommentParams) (db.Comment, error)
	EditFn           func(ctx context.Context, arg *db.UpdateCommentParams) (db.Comment, error)
	DeleteFn         func(ctx context.Context, arg *db.DeleteCommentParams) (db.Comment, error)
	ListByPostIDFn   func(ctx context.Context, arg *db.GetCommentsByPostIdParams) ([]db.GetCommentsByPostIdRow, error)
	ListByParentIDFn func(ctx context.Context, arg *db.GetRepliesByCommentIdParams) ([]db.GetRepliesByCommentIdRow, error)
}

func (r *fakeCommentRepository) Create(ctx context.Context, arg *db.CreateCommentParams) (db.Comment, error) {
	if r.CreateFn != nil {
		return r.CreateFn(ctx, arg)
	}
	return db.Comment{}, nil
}

func (r *fakeCommentRepository) Edit(ctx context.Context, arg *db.UpdateCommentParams) (db.Comment, error) {
	if r.EditFn != nil {
		return r.EditFn(ctx, arg)
	}
	return db.Comment{}, nil
}

func (r *fakeCommentRepository) Delete(ctx context.Context, arg *db.DeleteCommentParams) (db.Comment, error) {
	if r.DeleteFn != nil {
		return r.DeleteFn(ctx, arg)
	}
	return db.Comment{}, nil
}

func (r *fakeCommentRepository) ListByPostID(ctx context.Context, arg *db.GetCommentsByPostIdParams) ([]db.GetCommentsByPostIdRow, error) {
	if r.ListByPostIDFn != nil {
		return r.ListByPostIDFn(ctx, arg)
	}
	return []db.GetCommentsByPostIdRow{}, nil
}

func (r *fakeCommentRepository) ListByParentID(ctx context.Context, arg *db.GetRepliesByCommentIdParams) ([]db.GetRepliesByCommentIdRow, error) {
	if r.ListByParentIDFn != nil {
		return r.ListByParentIDFn(ctx, arg)
	}
	return []db.GetRepliesByCommentIdRow{}, nil
}

func testCommentAt(t *testing.T, postID uuid.UUID, id string, createdAt time.Time) db.GetCommentsByPostIdRow {
	t.Helper()

	return db.GetCommentsByPostIdRow{
		ID:           pgtype.UUID{Bytes: uuid.MustParse(id), Valid: true},
		Content:      "hello ripple",
		AuthorID:     pgtype.UUID{Bytes: uuid.New(), Valid: true},
		PostID:       pgtype.UUID{Bytes: postID, Valid: true},
		Status:       db.CommentStatusActive,
		CreatedAt:    pgtype.Timestamp{Time: createdAt, Valid: true},
		LikesCount:   1,
		RepliesCount: 1,
	}
}

func testReplyAt(t *testing.T, postID, parentID uuid.UUID, id string, createdAt time.Time) db.GetRepliesByCommentIdRow {
	t.Helper()

	return db.GetRepliesByCommentIdRow{
		ID:         pgtype.UUID{Bytes: uuid.MustParse(id), Valid: true},
		Content:    "hello ripple",
		AuthorID:   pgtype.UUID{Bytes: uuid.New(), Valid: true},
		PostID:     pgtype.UUID{Bytes: postID, Valid: true},
		ParentID:   pgtype.UUID{Bytes: parentID, Valid: true},
		Status:     db.CommentStatusActive,
		CreatedAt:  pgtype.Timestamp{Time: createdAt, Valid: true},
		LikesCount: 1,
	}
}
