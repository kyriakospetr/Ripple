// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"context"

	"github.com/google/uuid"
)

// UserService handles user-facing business operations.
type UserService struct {
	userRepo repository.UserRepositoryInterface
}

// NewUserService creates a UserService with its repository dependency.
func NewUserService(userRepo repository.UserRepositoryInterface) *UserService {
	return &UserService{userRepo: userRepo}
}

// Me returns the currently authenticated user's profile data.
func (us *UserService) Me(ctx context.Context, userId uuid.UUID) (dto.UserResponse, error) {
	user, err := us.userRepo.GetActiveByID(ctx, userId)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return ToUserResponse(&user), nil
}

// ToUserResponse maps a db.User into the API-facing UserResponse.
func ToUserResponse(u *db.User) dto.UserResponse {
	return dto.UserResponse{
		ID:          u.ID.Bytes,
		Username:    u.Username,
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		DateOfBirth: u.DateOfBirth.Time.Format("2006-01-02"),
	}
}
