// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"Ripple/internal/utils"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
)

const minSignupAgeYears = 13

var errRefreshSessionNotFound = errors.New("refresh session not found")

// AuthService handles sign-up, sign-in, sign-out, and refresh token rotation.
type AuthService struct {
	userRepo repository.UserRepositoryInterface
	cfg      *config.JWTConfig
	sessions refreshSessionStore
	logger   zerolog.Logger
}

// NewAuthService constructs an AuthService with its dependencies.
func NewAuthService(userRepo repository.UserRepositoryInterface, cfg *config.JWTConfig, redisClient *redis.Client, logger zerolog.Logger) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
		sessions: redisRefreshSessionStore{
			client: redisClient,
			logger: logger,
		},
		logger: logger,
	}
}

// SignUp creates a new user from the request and returns an auth token pair.
func (as *AuthService) SignUp(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.ToLower(strings.TrimSpace(req.Username))

	// "2006-01-02" is Go's date layout template, not a literal value.
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return dto.AuthResponse{}, apperrors.NewBadRequest("invalid date_of_birth, expected YYYY-MM-DD")
	}
	if err = validateDateOfBirth(dob, time.Now()); err != nil {
		return dto.AuthResponse{}, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	// Uniqueness is enforced by the DB as repository translates 23505 into apperrors.Conflict.
	user, err := as.userRepo.Create(ctx, &db.CreateUserParams{
		Username:     username,
		Email:        email,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		DateOfBirth:  pgtype.Date{Time: dob, Valid: true},
		PasswordHash: string(hashedPassword),
	})
	if err != nil {
		return dto.AuthResponse{}, err
	}

	return as.issueAuthResponse(ctx, &user)
}

// SignIn authenticates a user and returns auth tokens.
func (as *AuthService) SignIn(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := as.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			// Same error as wrong password to avoid leaking which emails exist.
			return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid credentials")
		}
		return dto.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid credentials")
	}

	return as.issueAuthResponse(ctx, &user)
}

// SignOut invalidates the refresh token's session. Other sessions for the same user are unaffected.
// Idempotent: a malformed or forged token is treated as a no-op so callers can always reach a
// logged-out state. Expired-but-genuine tokens still resolve to the right session and get deleted.
func (as *AuthService) SignOut(ctx context.Context, refreshToken string) error {
	claims, err := utils.ValidateRefreshTokenAllowExpired(as.cfg, refreshToken)
	if err != nil {
		return nil
	}
	if err := as.sessions.Delete(ctx, claims.Subject, claims.ID); err != nil {
		return err
	}
	return nil
}

// RefreshToken validates a refresh token, rotates it, and issues a new pair.
// A valid JWT whose session is missing or whose stored hash does not match
// all of that user's sessions are revoked.
func (as *AuthService) RefreshToken(ctx context.Context, refreshToken string) (dto.AuthResponse, error) {
	claims, err := utils.ValidateRefreshToken(as.cfg, refreshToken)
	if err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	storedHash, err := as.sessions.Get(ctx, claims.Subject, claims.ID)
	if errors.Is(err, errRefreshSessionNotFound) {
		as.sessions.RevokeAll(ctx, claims.Subject)
		as.logger.Warn().Str("user_id", claims.Subject).Str("jti", claims.ID).Msg("refresh token replay detected.. revoked all sessions")
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}
	if err != nil {
		return dto.AuthResponse{}, err
	}
	if !tokenHashesEqual(storedHash, hashToken(refreshToken)) {
		as.sessions.RevokeAll(ctx, claims.Subject)
		as.logger.Warn().Str("user_id", claims.Subject).Str("jti", claims.ID).Msg("refresh token hash mismatch.. revoked all sessions")
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
	}

	user, err := as.userRepo.GetActiveByID(ctx, id)
	if err != nil {
		// Deleted/missing user with a valid token treat as unauthorized
		if errors.Is(err, apperrors.ErrNotFound) {
			return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid refresh token")
		}
		return dto.AuthResponse{}, err
	}

	// Invalidate the presented session before issuing a new one.
	if err := as.sessions.Delete(ctx, claims.Subject, claims.ID); err != nil {
		return dto.AuthResponse{}, err
	}

	return as.issueAuthResponse(ctx, &user)
}

// issueAuthResponse generates a token pair for the user, persists the refresh token's hash, and assembles the AuthResponse.
func (as *AuthService) issueAuthResponse(ctx context.Context, user *db.User) (dto.AuthResponse, error) {
	pair, err := utils.GenerateTokenPair(as.cfg, user.ID.String())
	if err != nil {
		as.logger.Error().Err(err).Msg("failed to generate tokens")
		return dto.AuthResponse{}, err
	}
	if err := as.sessions.Store(ctx, user.ID.String(), pair.RefreshJTI, pair.RefreshToken, as.cfg.RefreshTokenExpiresIn); err != nil {
		return dto.AuthResponse{}, err
	}
	return dto.AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		User:         ToUserResponse(user),
	}, nil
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

// validateDateOfBirth rejects future dates and ages below minSignupAgeYears.
// "now" is passed in so the function is unit-testable without clock mocks.
func validateDateOfBirth(dob, now time.Time) error {
	if dob.After(now) {
		return apperrors.NewBadRequest("date_of_birth cannot be in the future")
	}
	minBirthDate := now.AddDate(-minSignupAgeYears, 0, 0)
	if dob.After(minBirthDate) {
		return apperrors.NewBadRequest("you must be at least 13 years old to sign up")
	}
	return nil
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
