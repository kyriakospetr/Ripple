// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/dto"
	"context"

	"github.com/google/uuid"
)

// AuthServiceInterface defines the public contract for auth-related business operations.
type AuthServiceInterface interface {
	SignUp(ctx context.Context, req *dto.SignUpRequest) (dto.AuthResponse, error)
	SignIn(ctx context.Context, req *dto.SignInRequest) (dto.AuthResponse, error)
	SignOut(ctx context.Context, refreshToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (dto.AuthResponse, error)
}

type UserServiceInterface interface {
	Me(ctx context.Context, userId uuid.UUID) (dto.UserResponse, error)
}
