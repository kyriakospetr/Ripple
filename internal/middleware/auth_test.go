package middleware_test

import (
	"Ripple/internal/config"
	"Ripple/internal/middleware"
	"Ripple/internal/testutil"
	"Ripple/internal/utils"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth_MissingAccessTokenCookie(t *testing.T) {
	router := newAuthTestRouter(t)

	rec := performAuthRequest(router, "")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "missing access token")
}

func TestAuth_InvalidAccessToken(t *testing.T) {
	router := newAuthTestRouter(t)

	rec := performAuthRequest(router, "not-a-jwt")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "invalid or expired access token")
}

func TestAuth_ValidBearerAccessToken(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	userID := uuid.NewString()
	pair, err := utils.GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	rec := performAuthBearerRequest(router, pair.AccessToken)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, userID, body["user_id"])
}

func TestAuth_BearerIgnoredWithoutMobileHeader(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	userID := uuid.NewString()
	pair, err := utils.GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/me", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "missing access token")
}

func TestAuth_AccessTokenSignedWithWrongSecret(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	token := signAccessToken(t, "wrong-secret-at-least-32-bytes", cfg.Issuer, uuid.NewString(), time.Now().Add(time.Hour))

	rec := performAuthRequest(router, token)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "invalid or expired access token")
}

func TestAuth_RefreshTokenInAccessCookie(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	userID := uuid.NewString()
	pair, err := utils.GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	rec := performAuthRequest(router, pair.RefreshToken)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "invalid or expired access token")
}

func TestAuth_ExpiredAccessToken(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	token := signAccessToken(t, cfg.AccessSecret, cfg.Issuer, uuid.NewString(), time.Now().Add(-time.Hour))

	rec := performAuthRequest(router, token)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertJSONError(t, rec, "invalid or expired access token")
}

func TestAuth_ValidAccessToken(t *testing.T) {
	cfg := testutil.TestJWTConfig()
	router := newAuthTestRouterWithConfig(t, cfg)
	userID := uuid.NewString()
	pair, err := utils.GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	rec := performAuthRequest(router, pair.AccessToken)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, userID, body["user_id"])
}

func newAuthTestRouter(t *testing.T) *gin.Engine {
	t.Helper()

	return newAuthTestRouterWithConfig(t, testutil.TestJWTConfig())
}

func newAuthTestRouterWithConfig(t *testing.T, jwtCfg *config.JWTConfig) *gin.Engine {
	t.Helper()

	router := testutil.NewHandlerTestRouter()
	router.GET("/me", middleware.Auth(jwtCfg), func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		require.True(t, exists)
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})
	return router
}

func performAuthRequest(router http.Handler, accessToken string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/me", http.NoBody)
	if accessToken != "" {
		req.AddCookie(&http.Cookie{
			Name:  "access_token",
			Value: accessToken,
		})
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func performAuthBearerRequest(router http.Handler, accessToken string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/me", http.NoBody)
	req.Header.Set("X-Client-Type", "mobile")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func signAccessToken(t *testing.T, secret, issuer, userID string, expiresAt time.Time) string {
	t.Helper()

	claims := utils.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   userID,
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{utils.AudienceAccess},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return tokenString
}

func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, message string) {
	t.Helper()

	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, message, body["error"])
}
