package services

import (
	"Ripple/internal/apperrors"
	db "Ripple/internal/models/generated"
	"Ripple/internal/testutil"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestUserService(userRepo *testutil.FakeUserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func TestUserService_Me(t *testing.T) {
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	svc := newTestUserService(userRepo)
	userID := uuid.New()

	var requestedUserID uuid.UUID
	userRepo.GetActiveByIDFn = func(ctx context.Context, id uuid.UUID) (db.User, error) {
		requestedUserID = id
		user := testutil.TestUser()
		user.ID = pgtype.UUID{Bytes: id, Valid: true}
		return user, nil
	}

	// Act
	res, err := svc.Me(ctx, userID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, userID, requestedUserID)
	assert.Equal(t, userID, res.ID)
	assert.Equal(t, "testuser", res.Username)
	assert.Equal(t, "test@example.com", res.Email)
}

func TestUserService_Me_UserNotFound(t *testing.T) {
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	svc := newTestUserService(userRepo)
	userID := uuid.New()

	userRepo.GetActiveByIDFn = func(ctx context.Context, id uuid.UUID) (db.User, error) {
		return db.User{}, apperrors.ErrNotFound
	}

	res, err := svc.Me(ctx, userID)

	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrNotFound)
	assert.Empty(t, res)
}
