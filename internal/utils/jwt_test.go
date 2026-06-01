package utils

import (
	"Ripple/internal/config"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateTokenPair(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	userID := "00000000-0000-0000-0000-000000000001"

	// Act
	pair, err := GenerateTokenPair(cfg, userID)

	// Assert
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
	assert.NotEmpty(t, pair.RefreshJTI)
	assert.NotEqual(t, pair.AccessToken, pair.RefreshToken)
}

func TestValidateAccessToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	userID := "00000000-0000-0000-0000-000000000001"
	pair, err := GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	// Act
	claims, err := ValidateAccessToken(cfg, pair.AccessToken)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, userID, claims.Subject)
	assert.Equal(t, cfg.Issuer, claims.Issuer)
	assert.Contains(t, claims.Audience, AudienceAccess)
	assert.NotEmpty(t, claims.ID)
}

func TestValidateRefreshToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	userID := "00000000-0000-0000-0000-000000000001"
	pair, err := GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	// Act
	claims, err := ValidateRefreshToken(cfg, pair.RefreshToken)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, userID, claims.Subject)
	assert.Equal(t, cfg.Issuer, claims.Issuer)
	assert.Equal(t, pair.RefreshJTI, claims.ID)
	assert.Contains(t, claims.Audience, AudienceRefresh)
}

func TestValidateAccessToken_RejectsRefreshToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	pair, err := GenerateTokenPair(cfg, "user-id")
	require.NoError(t, err)

	// Act
	claims, err := ValidateAccessToken(cfg, pair.RefreshToken)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateRefreshToken_RejectsAccessToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	pair, err := GenerateTokenPair(cfg, "user-id")
	require.NoError(t, err)

	// Act
	claims, err := ValidateRefreshToken(cfg, pair.AccessToken)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateAccessToken_RejectsWrongIssuer(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	pair, err := GenerateTokenPair(cfg, "user-id")
	require.NoError(t, err)

	otherCfg := *cfg
	otherCfg.Issuer = "other-issuer"

	// Act
	claims, err := ValidateAccessToken(&otherCfg, pair.AccessToken)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateAccessToken_RejectsWrongSecret(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	pair, err := GenerateTokenPair(cfg, "user-id")
	require.NoError(t, err)

	otherCfg := *cfg
	otherCfg.AccessSecret = "different-access-secret-at-least-32-bytes"

	// Act
	claims, err := ValidateAccessToken(&otherCfg, pair.AccessToken)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateRefreshToken_RejectsExpiredToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	cfg.RefreshTokenExpiresIn = -time.Hour
	pair, err := GenerateTokenPair(cfg, "user-id")
	require.NoError(t, err)

	// Act
	claims, err := ValidateRefreshToken(cfg, pair.RefreshToken)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateRefreshTokenAllowExpired_AcceptsExpiredToken(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	cfg.RefreshTokenExpiresIn = -time.Hour
	userID := "00000000-0000-0000-0000-000000000001"
	pair, err := GenerateTokenPair(cfg, userID)
	require.NoError(t, err)

	// Act
	claims, err := ValidateRefreshTokenAllowExpired(cfg, pair.RefreshToken)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, userID, claims.Subject)
	assert.Equal(t, pair.RefreshJTI, claims.ID)
}

func TestValidateToken_RejectsUnexpectedSigningMethod(t *testing.T) {
	// Arrange
	cfg := testJWTConfig()
	token := unsignedToken(t, cfg.Issuer, AudienceAccess)

	// Act
	claims, err := ValidateAccessToken(cfg, token)

	// Assert
	require.Error(t, err)
	assert.Nil(t, claims)
}

func unsignedToken(t *testing.T, issuer, audience string) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-id",
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	return tokenString
}

func testJWTConfig() *config.JWTConfig {
	return &config.JWTConfig{
		Issuer:                "ripple-test",
		AccessSecret:          "test-access-secret-at-least-32-bytes",
		RefreshSecret:         "test-refresh-secret-at-least-32-bytes",
		AccessTokenExpiresIn:  15 * time.Minute,
		RefreshTokenExpiresIn: 7 * 24 * time.Hour,
	}
}
