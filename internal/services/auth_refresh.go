// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	"Ripple/internal/utils"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

var errRefreshSessionNotFound = errors.New("refresh session not found")

// SignOut invalidates the refresh token's session. Other sessions for the same user are unaffected.
// Idempotent: a malformed or forged token is treated as a no-op so callers can always reach a
// logged-out state. Expired-but-genuine tokens still resolve to the right session and get deleted.
func (s *AuthService) SignOut(ctx context.Context, refreshToken string) error {
	claims, err := utils.ValidateRefreshTokenAllowExpired(s.cfg, refreshToken)
	if err != nil {
		return nil
	}
	if err := s.sessions.Delete(ctx, claims.Subject, claims.ID); err != nil {
		return err
	}
	return nil
}

// RefreshToken validates a refresh token, rotates it, and issues a new pair.
// A valid JWT whose session is missing or whose stored hash does not match
// all of that user's sessions are revoked.
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (dto.AuthResponse, error) {
	claims, err := utils.ValidateRefreshToken(s.cfg, refreshToken)
	if err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	storedHash, err := s.sessions.Get(ctx, claims.Subject, claims.ID)
	if errors.Is(err, errRefreshSessionNotFound) {
		s.sessions.RevokeAll(ctx, claims.Subject)
		s.logger.Warn().Str("user_id", claims.Subject).Str("jti", claims.ID).Msg("refresh token replay detected.. revoked all sessions")
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}
	if err != nil {
		return dto.AuthResponse{}, err
	}
	if !tokenHashesEqual(storedHash, hashToken(refreshToken)) {
		s.sessions.RevokeAll(ctx, claims.Subject)
		s.logger.Warn().Str("user_id", claims.Subject).Str("jti", claims.ID).Msg("refresh token hash mismatch.. revoked all sessions")
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	user, err := s.r.GetActiveByID(ctx, id)
	if err != nil {
		// Deleted/missing user with a valid token is treated as unauthorized.
		if apperrors.IsNotFound(err) {
			return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
		}
		return dto.AuthResponse{}, err
	}

	// Invalidate the presented session before issuing a new one.
	if err := s.sessions.Delete(ctx, claims.Subject, claims.ID); err != nil {
		return dto.AuthResponse{}, err
	}

	return s.issueAuthResponse(ctx, &user)
}

type refreshSessionStore interface {
	Store(ctx context.Context, userID, jti, refreshToken string, ttl time.Duration) error
	Get(ctx context.Context, userID, jti string) (string, error)
	Delete(ctx context.Context, userID, jti string) error
	RevokeAll(ctx context.Context, userID string)
}

type redisRefreshSessionStore struct {
	client *redis.Client
	logger zerolog.Logger
}

func (s redisRefreshSessionStore) Store(ctx context.Context, userID, jti, refreshToken string, ttl time.Duration) error {
	if err := s.client.Set(ctx, sessionKey(userID, jti), hashToken(refreshToken), ttl).Err(); err != nil {
		s.logger.Error().Err(err).Msg("failed to store refresh token")
		return err
	}
	return nil
}

func (s redisRefreshSessionStore) Get(ctx context.Context, userID, jti string) (string, error) {
	storedHash, err := s.client.Get(ctx, sessionKey(userID, jti)).Result()
	if errors.Is(err, redis.Nil) {
		return "", errRefreshSessionNotFound
	}
	return storedHash, err
}

func (s redisRefreshSessionStore) Delete(ctx context.Context, userID, jti string) error {
	if err := s.client.Del(ctx, sessionKey(userID, jti)).Err(); err != nil {
		s.logger.Error().Err(err).Msg("failed to delete refresh token")
		return err
	}
	return nil
}

func (s redisRefreshSessionStore) RevokeAll(ctx context.Context, userID string) {
	pattern := "refresh:" + userID + ":*"
	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		s.logger.Error().Err(err).Str("user_id", userID).Msg("failed to scan refresh sessions")
		return
	}
	if len(keys) == 0 {
		return
	}
	if err := s.client.Del(ctx, keys...).Err(); err != nil {
		s.logger.Error().Err(err).Str("user_id", userID).Msg("failed to revoke refresh sessions")
	}
}

// hashToken returns the hex-encoded SHA-256 of a token, used as the value stored in Redis
// so the raw token never lives at rest.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func tokenHashesEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// sessionKey builds the Redis key for a single refresh session.
func sessionKey(userID, jti string) string { return "refresh:" + userID + ":" + jti }
