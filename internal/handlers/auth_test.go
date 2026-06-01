package handlers

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	"Ripple/internal/testutil"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthHandler_SignUp(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signup", handler.SignUp)

	reqBody := testutil.ValidSignUpRequest()
	var receivedReq *dto.SignUpRequest

	authService.SignUpFn = func(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error) {
		receivedReq = req
		return testutil.AuthResponse(), nil
	}

	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/signup", reqBody)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.NotNil(t, receivedReq)
	assert.Equal(t, reqBody.Email, receivedReq.Email)
	assertAuthCookies(t, rec)
	assertAuthWithCookiesResponse(t, rec, testutil.AuthResponse().User)
}

func TestAuthHandler_SignUp_MobileResponse(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signup", handler.SignUp)

	// Act
	rec := performMobileJSONRequest(t, router, http.MethodPost, "/signup", testutil.ValidSignUpRequest())

	// Assert
	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
	assertAuthResponse(t, rec, testutil.AuthResponse())
}

func TestAuthHandler_SignUp_ServiceError(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signup", handler.SignUp)

	authService.SignUpFn = func(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error) {
		return dto.AuthResponse{}, apperrors.NewConflict("email already registered")
	}

	// Act
	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/signup", testutil.ValidSignUpRequest())

	// Assert
	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
	assert.JSONEq(t, `{"error":"email already registered"}`, rec.Body.String())
}

func TestAuthHandler_SignIn(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signin", handler.SignIn)

	reqBody := testutil.ValidSignInRequest()
	var receivedReq *dto.SignInRequest

	authService.SignInFn = func(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error) {
		receivedReq = req
		return testutil.AuthResponse(), nil
	}

	// Act
	rec := testutil.PerformJSONRequest(t, router, http.MethodPost, "/signin", reqBody)

	// Assert
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, receivedReq)
	assert.Equal(t, reqBody.Email, receivedReq.Email)
	assertAuthCookies(t, rec)
	assertAuthWithCookiesResponse(t, rec, testutil.AuthResponse().User)
}

func TestAuthHandler_SignIn_MobileResponse(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signin", handler.SignIn)

	// Act
	rec := performMobileJSONRequest(t, router, http.MethodPost, "/signin", testutil.ValidSignInRequest())

	// Assert
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
	assertAuthResponse(t, rec, testutil.AuthResponse())
}

func TestAuthHandler_RefreshToken(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/refresh", handler.RefreshToken)
	var receivedRefreshToken string

	authService.RefreshTokenFn = func(ctx context.Context, refreshToken string) (dto.AuthResponse, error) {
		receivedRefreshToken = refreshToken
		return testutil.AuthResponse(), nil
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/refresh", http.NoBody)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh-token"})
	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "old-refresh-token", receivedRefreshToken)
	assertAuthCookies(t, rec)
	assertAuthWithCookiesResponse(t, rec, testutil.AuthResponse().User)
}

func TestAuthHandler_RefreshToken_MobileBearer(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/refresh", handler.RefreshToken)
	var receivedRefreshToken string

	authService.RefreshTokenFn = func(ctx context.Context, refreshToken string) (dto.AuthResponse, error) {
		receivedRefreshToken = refreshToken
		return testutil.AuthResponse(), nil
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/refresh", http.NoBody)
	req.Header.Set("X-Client-Type", "mobile")
	req.Header.Set("Authorization", "Bearer mobile-refresh-token")
	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "mobile-refresh-token", receivedRefreshToken)
	assert.Empty(t, rec.Result().Cookies())
	assertAuthResponse(t, rec, testutil.AuthResponse())
}

func TestAuthHandler_RefreshToken_MissingCookie(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/refresh", handler.RefreshToken)

	// Act
	rec := testutil.PerformRequest(router, http.MethodPost, "/refresh", nil)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"error":"Missing refresh token"}`, rec.Body.String())
	assert.False(t, authService.RefreshTokenCalled)
}

func TestAuthHandler_SignOut(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signout", handler.SignOut)
	var receivedRefreshToken string

	authService.SignOutFn = func(ctx context.Context, refreshToken string) error {
		receivedRefreshToken = refreshToken
		return nil
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/signout", http.NoBody)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "refresh-token"})
	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "refresh-token", receivedRefreshToken)
	assertClearedAuthCookies(t, rec)
}

func TestAuthHandler_SignOut_MobileBearer(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signout", handler.SignOut)
	var receivedRefreshToken string

	authService.SignOutFn = func(ctx context.Context, refreshToken string) error {
		receivedRefreshToken = refreshToken
		return nil
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/signout", http.NoBody)
	req.Header.Set("X-Client-Type", "mobile")
	req.Header.Set("Authorization", "Bearer mobile-refresh-token")
	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "mobile-refresh-token", receivedRefreshToken)
	assert.Empty(t, rec.Result().Cookies())
}

func TestAuthHandler_SignOut_MissingCookie(t *testing.T) {
	// Arrange
	authService := testutil.NewFakeAuthService()
	handler := NewAuthHandler(authService, testutil.TestJWTConfig())
	router := testutil.NewHandlerTestRouter()
	router.POST("/signout", handler.SignOut)

	// Act
	rec := testutil.PerformRequest(router, http.MethodPost, "/signout", nil)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"error":"Missing refresh token"}`, rec.Body.String())
	assert.False(t, authService.SignOutCalled)
}

func assertAuthCookies(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	accessCookie := testutil.ResponseCookie(t, rec, "access_token")
	refreshCookie := testutil.ResponseCookie(t, rec, "refresh_token")

	assert.Equal(t, "access-token", accessCookie.Value)
	assert.Equal(t, "refresh-token", refreshCookie.Value)
	assert.True(t, accessCookie.HttpOnly)
	assert.True(t, refreshCookie.HttpOnly)
}

func assertClearedAuthCookies(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	accessCookie := testutil.ResponseCookie(t, rec, "access_token")
	refreshCookie := testutil.ResponseCookie(t, rec, "refresh_token")

	assert.Empty(t, accessCookie.Value)
	assert.Empty(t, refreshCookie.Value)
	assert.True(t, accessCookie.HttpOnly)
	assert.True(t, refreshCookie.HttpOnly)
}

func assertAuthResponse(t *testing.T, rec *httptest.ResponseRecorder, want dto.AuthResponse) {
	t.Helper()

	var body dto.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, want.AccessToken, body.AccessToken)
	assert.Equal(t, want.RefreshToken, body.RefreshToken)
	assert.Equal(t, want.User, body.User)
}

func assertAuthWithCookiesResponse(t *testing.T, rec *httptest.ResponseRecorder, want dto.UserResponse) {
	t.Helper()

	var body dto.AuthWithCookiesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, want, body.User)
	assert.NotContains(t, rec.Body.String(), "access_token")
	assert.NotContains(t, rec.Body.String(), "refresh_token")
}

func performMobileJSONRequest(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-Type", "mobile")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
