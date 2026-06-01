// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/config"
	"Ripple/internal/dto"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TestJWTConfig returns a deterministic JWT config for tests.
func TestJWTConfig() *config.JWTConfig {
	return &config.JWTConfig{
		Issuer:                "ripple-test",
		AccessSecret:          "test-access-secret-at-least-32-bytes",
		RefreshSecret:         "test-refresh-secret-at-least-32-bytes",
		AccessTokenExpiresIn:  15 * time.Minute,
		RefreshTokenExpiresIn: 7 * 24 * time.Hour,
	}
}

// ValidSignUpRequest returns a valid sign-up request fixture.
func ValidSignUpRequest() dto.SignUpRequest {
	return dto.SignUpRequest{
		Username:    "TestUser",
		Email:       "TEST@example.com",
		FirstName:   "Test",
		LastName:    "User",
		DateOfBirth: "2000-01-01",
		Password:    "password123",
	}
}

// ValidSignInRequest returns a valid sign-in request fixture.
func ValidSignInRequest() dto.SignInRequest {
	return dto.SignInRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
}

// AuthResponse returns a successful auth response fixture.
func AuthResponse() dto.AuthResponse {
	return dto.AuthResponse{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		User: dto.UserResponse{
			ID:          uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			Username:    "testuser",
			Email:       "test@example.com",
			FirstName:   "Test",
			LastName:    "User",
			DateOfBirth: "2000-01-01",
		},
	}
}

// FakeAuthService is a configurable auth service test double.
type FakeAuthService struct {
	SignUpFn       func(context.Context, *dto.SignUpRequest) (dto.AuthResponse, error)
	SignInFn       func(context.Context, *dto.SignInRequest) (dto.AuthResponse, error)
	SignOutFn      func(context.Context, string) error
	RefreshTokenFn func(context.Context, string) (dto.AuthResponse, error)

	SignOutCalled      bool
	RefreshTokenCalled bool
}

// NewFakeAuthService returns a fake auth service with default successful behavior.
func NewFakeAuthService() *FakeAuthService {
	return &FakeAuthService{}
}

// SignUp calls SignUpFn when set, otherwise returns AuthResponse.
func (s *FakeAuthService) SignUp(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error) {
	if s.SignUpFn != nil {
		return s.SignUpFn(ctx, req)
	}
	return AuthResponse(), nil
}

// SignIn calls SignInFn when set, otherwise returns AuthResponse.
func (s *FakeAuthService) SignIn(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error) {
	if s.SignInFn != nil {
		return s.SignInFn(ctx, req)
	}
	return AuthResponse(), nil
}

// SignOut records the call and delegates to SignOutFn when set.
func (s *FakeAuthService) SignOut(ctx context.Context, refreshToken string) error {
	s.SignOutCalled = true
	if s.SignOutFn != nil {
		return s.SignOutFn(ctx, refreshToken)
	}
	return nil
}

// RefreshToken records the call and delegates to RefreshTokenFn when set.
func (s *FakeAuthService) RefreshToken(ctx context.Context, refreshToken string) (dto.AuthResponse, error) {
	s.RefreshTokenCalled = true
	if s.RefreshTokenFn != nil {
		return s.RefreshTokenFn(ctx, refreshToken)
	}
	return AuthResponse(), nil
}

// FakeRefreshSessionStore is an in-memory refresh session store test double.
type FakeRefreshSessionStore struct {
	StoreFn     func(context.Context, string, string, string, time.Duration) error
	GetFn       func(context.Context, string, string) (string, error)
	DeleteFn    func(context.Context, string, string) error
	RevokeAllFn func(context.Context, string)

	Values            map[string]string
	MissingSessionErr error
}

// NewFakeRefreshSessionStore returns an empty fake refresh session store.
func NewFakeRefreshSessionStore() *FakeRefreshSessionStore {
	return &FakeRefreshSessionStore{
		Values:            map[string]string{},
		MissingSessionErr: errors.New("refresh session not found"),
	}
}

// Store records a refresh token hash unless StoreFn is set.
func (s *FakeRefreshSessionStore) Store(ctx context.Context, userID, jti, refreshToken string, ttl time.Duration) error {
	if s.StoreFn != nil {
		return s.StoreFn(ctx, userID, jti, refreshToken, ttl)
	}
	s.Values[RefreshSessionKey(userID, jti)] = HashToken(refreshToken)
	return nil
}

// Get returns a stored refresh token hash unless GetFn is set.
func (s *FakeRefreshSessionStore) Get(ctx context.Context, userID, jti string) (string, error) {
	if s.GetFn != nil {
		return s.GetFn(ctx, userID, jti)
	}
	value, ok := s.Values[RefreshSessionKey(userID, jti)]
	if !ok {
		return "", s.MissingSessionErr
	}
	return value, nil
}

// Delete removes a refresh session unless DeleteFn is set.
func (s *FakeRefreshSessionStore) Delete(ctx context.Context, userID, jti string) error {
	if s.DeleteFn != nil {
		return s.DeleteFn(ctx, userID, jti)
	}
	delete(s.Values, RefreshSessionKey(userID, jti))
	return nil
}

// RevokeAll removes every refresh session for a user unless RevokeAllFn is set.
func (s *FakeRefreshSessionStore) RevokeAll(ctx context.Context, userID string) {
	if s.RevokeAllFn != nil {
		s.RevokeAllFn(ctx, userID)
		return
	}
	for key := range s.Values {
		if strings.HasPrefix(key, "refresh:"+userID+":") {
			delete(s.Values, key)
		}
	}
}

// RefreshSessionKey returns the fake store key for a refresh session.
func RefreshSessionKey(userID, jti string) string {
	return "refresh:" + userID + ":" + jti
}

// HashToken returns the SHA-256 hex hash used by auth refresh sessions.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
