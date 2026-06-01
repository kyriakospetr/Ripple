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
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
)

const minSignupAgeYears = 13

// AuthService handles sign-up, sign-in, sign-out, and refresh token rotation.
type AuthService struct {
	r        repository.UserRepositoryInterface
	cfg      *config.JWTConfig
	sessions refreshSessionStore
	logger   zerolog.Logger
}

// NewAuthService constructs an AuthService with its dependencies.
func NewAuthService(userRepo repository.UserRepositoryInterface, cfg *config.JWTConfig, redisClient *redis.Client, logger zerolog.Logger) *AuthService {
	return &AuthService{
		r:   userRepo,
		cfg: cfg,
		sessions: redisRefreshSessionStore{
			client: redisClient,
			logger: logger,
		},
		logger: logger,
	}
}

// SignUp creates a new user from the request and returns an auth token pair.
func (s *AuthService) SignUp(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error) {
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
	user, err := s.r.Create(ctx, &db.CreateUserParams{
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

	return s.issueAuthResponse(ctx, &user)
}

// SignIn authenticates a user and returns auth tokens.
func (s *AuthService) SignIn(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.r.GetByEmail(ctx, email)
	if err != nil {
		if apperrors.IsNotFound(err) {
			// Same error as wrong password to avoid leaking which emails exist.
			return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid credentials")
		}
		return dto.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return dto.AuthResponse{}, apperrors.NewUnauthorized("invalid credentials")
	}

	return s.issueAuthResponse(ctx, &user)
}

// issueAuthResponse generates a token pair for the user, persists the refresh token's hash, and assembles the AuthResponse.
func (s *AuthService) issueAuthResponse(ctx context.Context, user *db.User) (dto.AuthResponse, error) {
	pair, err := utils.GenerateTokenPair(s.cfg, user.ID.String())
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to generate tokens")
		return dto.AuthResponse{}, err
	}
	if err := s.sessions.Store(ctx, user.ID.String(), pair.RefreshJTI, pair.RefreshToken, s.cfg.RefreshTokenExpiresIn); err != nil {
		return dto.AuthResponse{}, err
	}
	return dto.AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		User:         ToUserResponse(user),
	}, nil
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
