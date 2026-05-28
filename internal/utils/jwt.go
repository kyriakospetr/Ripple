// Package utils provides utility functions for the application.
package utils

import (
	"Ripple/internal/config"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Audience values pin each token to its intended purpose so an access token cannot be
// presented where a refresh token is expected (and vice versa), even if secrets are shared.
const (
	AudienceAccess  = "ripple-access"
	AudienceRefresh = "ripple-refresh"
)

// Claims holds the JWT claims for authenticated users.
// Intentionally minimal: only the standard claims needed for authentication.
// User ID lives in Subject ("sub"). Profile data (email, username, etc.) is
// fetched from the database when needed to avoid stale data and PII exposure
// in the token payload (which is base64-encoded, not encrypted).
type Claims struct {
	jwt.RegisteredClaims
}

// TokenPair carries a signed access/refresh pair plus the refresh token's jti,
// which the service layer uses to key per-session state in Redis.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	RefreshJTI   string
}

// GenerateTokenPair creates and returns a signed access and refresh token pair.
func GenerateTokenPair(cfg *config.JWTConfig, userID string) (TokenPair, error) {
	now := time.Now()

	accessClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   userID,
			Issuer:    cfg.Issuer,
			Audience:  jwt.ClaimStrings{AudienceAccess},
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.AccessTokenExpiresIn)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := at.SignedString([]byte(cfg.AccessSecret))
	if err != nil {
		return TokenPair{}, err
	}

	jti := uuid.NewString()
	refreshClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			Issuer:    cfg.Issuer,
			Audience:  jwt.ClaimStrings{AudienceRefresh},
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.RefreshTokenExpiresIn)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := rt.SignedString([]byte(cfg.RefreshSecret))
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		RefreshJTI:   jti,
	}, nil
}

// ValidateAccessToken parses and validates an access token, enforcing the access audience and issuer.
func ValidateAccessToken(cfg *config.JWTConfig, tokenString string) (*Claims, error) {
	return validateToken(tokenString, cfg.AccessSecret, cfg.Issuer, AudienceAccess, false)
}

// ValidateRefreshToken parses and validates a refresh token, enforcing the refresh audience and issuer.
func ValidateRefreshToken(cfg *config.JWTConfig, tokenString string) (*Claims, error) {
	return validateToken(tokenString, cfg.RefreshSecret, cfg.Issuer, AudienceRefresh, false)
}

// ValidateRefreshTokenAllowExpired verifies signature/issuer/audience but accepts an expired token.
// Used for logout, where an expired refresh token should still let the caller identify
// and delete the matching session.
func ValidateRefreshTokenAllowExpired(cfg *config.JWTConfig, tokenString string) (*Claims, error) {
	return validateToken(tokenString, cfg.RefreshSecret, cfg.Issuer, AudienceRefresh, true)
}

// validateToken is the shared implementation. It pins the signing method to HMAC to defeat
// algorithm-confusion attacks (alg:none, HS/RS swap), and validates iss/aud to prevent
// cross-context token reuse.
func validateToken(tokenString, secret, issuer, audience string, allowExpired bool) (*Claims, error) {
	parser := jwt.NewParser(
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	)
	token, err := parser.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		if !allowExpired || !errors.Is(err, jwt.ErrTokenExpired) {
			return nil, err
		}
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid token")
	}
	if !allowExpired && !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
