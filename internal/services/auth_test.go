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
	"golang.org/x/crypto/bcrypt"
)

func newTestAuthService(userRepo *testutil.FakeUserRepository, sessions *testutil.FakeRefreshSessionStore) *AuthService {
	sessions.MissingSessionErr = errRefreshSessionNotFound
	return &AuthService{
		userRepo: userRepo,
		cfg:      testutil.TestJWTConfig(),
		sessions: sessions,
	}
}

func TestAuthService_SignUp(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	var createdUser *db.CreateUserParams

	userRepo.CreateFn = func(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
		createdUser = arg
		return testutil.UserFromCreateParams(arg), nil
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, createdUser)

	assert.Equal(t, "test@example.com", createdUser.Email)
	assert.Equal(t, "testuser", createdUser.Username)
	assert.NotEqual(t, req.Password, createdUser.PasswordHash)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(createdUser.PasswordHash), []byte(req.Password)))

	assert.Equal(t, "test@example.com", res.User.Email)
	assert.Equal(t, "testuser", res.User.Username)
	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_SignUp_InvalidDateOfBirthFormat(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	req.DateOfBirth = "not-a-date"
	createCalled := false

	userRepo.CreateFn = func(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
		createCalled = true
		return db.User{}, nil
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
	assert.False(t, createCalled)
}

func TestAuthService_SignUp_UnderMinimumAge(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	req.DateOfBirth = time.Now().AddDate(-minSignupAgeYears, 0, 1).Format("2006-01-02")
	createCalled := false

	userRepo.CreateFn = func(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
		createCalled = true
		return db.User{}, nil
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
	assert.False(t, createCalled)
}

func TestAuthService_SignUp_FutureDateOfBirth(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	req.DateOfBirth = time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	createCalled := false

	userRepo.CreateFn = func(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
		createCalled = true
		return db.User{}, nil
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
	assert.False(t, createCalled)
}

func TestAuthService_SignUp_RepositoryError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	wantErr := apperrors.NewConflict("email already exists")

	userRepo.CreateFn = func(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
		return db.User{}, wantErr
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Same(t, wantErr, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignUp_StoreSessionError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignUpRequest())
	wantErr := errors.New("store session failed")

	sessions.StoreFn = func(ctx context.Context, userID, jti, refreshToken string, ttl time.Duration) error {
		return wantErr
	}

	// Act
	res, err := svc.SignUp(ctx, req)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignIn(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignInRequest())
	req.Email = " TEST@example.COM "
	var requestedEmail string

	userRepo.GetByEmailFn = func(ctx context.Context, email string) (db.User, error) {
		requestedEmail = email
		return testutil.TestUser(), nil
	}

	// Act
	res, err := svc.SignIn(ctx, req)

	// Assert
	require.NoError(t, err)

	assert.Equal(t, "test@example.com", requestedEmail)
	assert.Equal(t, "test@example.com", res.User.Email)
	assert.Equal(t, "testuser", res.User.Username)
	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	assert.Len(t, sessions.Values, 1)
}

func TestAuthService_SignIn_UserNotFound(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignInRequest())

	userRepo.GetByEmailFn = func(ctx context.Context, email string) (db.User, error) {
		return db.User{}, apperrors.ErrNotFound
	}

	// Act
	res, err := svc.SignIn(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignIn_InvalidPassword(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignInRequest())
	req.Password = "wrong-password"

	// Act
	res, err := svc.SignIn(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignIn_RepositoryError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignInRequest())
	wantErr := errors.New("database failed")

	userRepo.GetByEmailFn = func(ctx context.Context, email string) (db.User, error) {
		return db.User{}, wantErr
	}

	// Act
	res, err := svc.SignIn(ctx, req)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

func TestAuthService_SignIn_StoreSessionError(t *testing.T) {
	// Arrange
	ctx := context.Background()
	userRepo := testutil.NewFakeUserRepository()
	sessions := testutil.NewFakeRefreshSessionStore()
	svc := newTestAuthService(userRepo, sessions)
	req := testutil.Ptr(testutil.ValidSignInRequest())
	wantErr := errors.New("store session failed")

	sessions.StoreFn = func(ctx context.Context, userID, jti, refreshToken string, ttl time.Duration) error {
		return wantErr
	}

	// Act
	res, err := svc.SignIn(ctx, req)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
	assert.Empty(t, res)
	assert.Empty(t, sessions.Values)
}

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
		return db.User{}, apperrors.ErrNotFound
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
