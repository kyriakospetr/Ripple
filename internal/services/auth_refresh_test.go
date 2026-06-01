package services

import (
	"Ripple/internal/apperrors"
	db "Ripple/internal/models/generated"
	"Ripple/internal/testutil"
	"Ripple/internal/utils"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthService_RefreshToken(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)
	oldClaims := mustValidateRefreshToken(t, svc, refreshToken)

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.NoError(t, err)

	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	assert.NotEqual(t, refreshToken, res.RefreshToken)
	assert.Len(t, sessions.Values, 1)
	assert.NotContains(t, sessions.Values, testutil.RefreshSessionKey(oldClaims.Subject, oldClaims.ID))
}

func TestAuthService_RefreshToken_InvalidToken(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)

	// Act
	res, err := svc.RefreshToken(ctx, "not-a-token")

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_RefreshToken_ExpiredToken(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	svc.cfg.RefreshTokenExpiresIn = -time.Hour
	refreshToken := signInForRefreshToken(t, ctx, svc)

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_RefreshToken_InvalidUserID(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	pair, err := utils.GenerateTokenPair(svc.cfg, "not-a-uuid")
	require.NoError(t, err)
	require.NoError(t, sessions.Store(ctx, "not-a-uuid", pair.RefreshJTI, pair.RefreshToken, svc.cfg.RefreshTokenExpiresIn))

	// Act
	res, err := svc.RefreshToken(ctx, pair.RefreshToken)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_RefreshToken_MissingSessionRevokesAll(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)
	revokeAllCalled := false
	sessions.Values = map[string]string{}

	sessions.RevokeAllFn = func(ctx context.Context, userID string) {
		revokeAllCalled = true
	}

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.True(t, revokeAllCalled)
}

func TestAuthService_RefreshToken_HashMismatchRevokesAll(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)
	claims := mustValidateRefreshToken(t, svc, refreshToken)
	sessions.Values[testutil.RefreshSessionKey(claims.Subject, claims.ID)] = testutil.HashToken("different-token")
	sessions.Values[testutil.RefreshSessionKey(claims.Subject, "other-session")] = "other-hash"

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_RefreshToken_UserNotFound(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)

	userRepo.GetActiveByIDFn = func(ctx context.Context, id uuid.UUID) (db.User, error) {
		return db.User{}, apperrors.NewNotFound("not found")
	}

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_RefreshToken_DeleteOldSessionError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)
	wantErr := errors.New("delete session failed")

	sessions.DeleteFn = func(ctx context.Context, userID, jti string) error {
		return wantErr
	}

	// Act
	res, err := svc.RefreshToken(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
	assert.Empty(t, res)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_SignOut(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)

	// Act
	err := svc.SignOut(ctx, refreshToken)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignOut_InvalidTokenIsNoop(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)

	// Act
	err := svc.SignOut(ctx, "not-a-token")

	// Assert
	require.NoError(t, err)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignOut_ExpiredTokenDeletesSession(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	svc.cfg.RefreshTokenExpiresIn = -time.Hour
	refreshToken := signInForRefreshToken(t, ctx, svc)

	// Act
	err := svc.SignOut(ctx, refreshToken)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignOut_DeleteError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	refreshToken := signInForRefreshToken(t, ctx, svc)
	wantErr := errors.New("delete session failed")

	sessions.DeleteFn = func(ctx context.Context, userID, jti string) error {
		return wantErr
	}

	// Act
	err := svc.SignOut(ctx, refreshToken)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

func signInForRefreshToken(t *testing.T, ctx context.Context, svc *AuthService) string {
	t.Helper()

	res, err := svc.SignIn(ctx, testutil.Ptr(testutil.ValidSignInRequest()))
	require.NoError(t, err)
	require.NotEmpty(t, res.RefreshToken)

	return res.RefreshToken
}

func mustValidateRefreshToken(t *testing.T, svc *AuthService, token string) *utils.Claims {
	t.Helper()

	claims, err := utils.ValidateRefreshToken(svc.cfg, token)
	require.NoError(t, err)

	return claims
}
