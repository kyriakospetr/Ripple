// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

// FakeUserRepository is a configurable user repository test double.
type FakeUserRepository struct {
	CreateFn        func(context.Context, *db.CreateUserParams) (db.User, error)
	GetActiveByIDFn func(context.Context, uuid.UUID) (db.User, error)
	GetByUsernameFn func(context.Context, string) (db.User, error)
	GetByEmailFn    func(context.Context, string) (db.User, error)
}

// NewFakeUserRepository returns a fake user repository with default successful behavior.
func NewFakeUserRepository() *FakeUserRepository {
	return &FakeUserRepository{}
}

// Create calls CreateFn when set, otherwise returns TestUser.
func (r *FakeUserRepository) Create(ctx context.Context, arg *db.CreateUserParams) (db.User, error) {
	if r.CreateFn != nil {
		return r.CreateFn(ctx, arg)
	}
	return TestUser(), nil
}

// GetActiveByID calls GetActiveByIDFn when set, otherwise returns TestUser with id.
func (r *FakeUserRepository) GetActiveByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	if r.GetActiveByIDFn != nil {
		return r.GetActiveByIDFn(ctx, id)
	}
	user := TestUser()
	user.ID = pgtype.UUID{Bytes: id, Valid: true}
	return user, nil
}

// GetByUsername calls GetByUsernameFn when set, otherwise returns TestUser.
func (r *FakeUserRepository) GetByUsername(ctx context.Context, username string) (db.User, error) {
	if r.GetByUsernameFn != nil {
		return r.GetByUsernameFn(ctx, username)
	}
	return TestUser(), nil
}

// GetByEmail calls GetByEmailFn when set, otherwise returns TestUser.
func (r *FakeUserRepository) GetByEmail(ctx context.Context, email string) (db.User, error) {
	if r.GetByEmailFn != nil {
		return r.GetByEmailFn(ctx, email)
	}
	return TestUser(), nil
}

// UserFromCreateParams returns a user fixture populated from create params.
func UserFromCreateParams(arg *db.CreateUserParams) db.User {
	user := TestUser()
	user.Username = arg.Username
	user.Email = arg.Email
	user.FirstName = arg.FirstName
	user.LastName = arg.LastName
	user.DateOfBirth = arg.DateOfBirth
	user.PasswordHash = arg.PasswordHash
	return user
}

// TestUser returns a deterministic user fixture.
func TestUser() db.User {
	id := uuid.New()
	return db.User{
		ID:           pgtype.UUID{Bytes: id, Valid: true},
		Username:     "testuser",
		Email:        "test@example.com",
		FirstName:    "Test",
		LastName:     "User",
		DateOfBirth:  pgtype.Date{Time: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
		PasswordHash: MustHashPassword("password123"),
	}
}

// MustHashPassword returns a bcrypt hash or panics.
func MustHashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

// FakeUserService is a configurable user service test double.
type FakeUserService struct {
	MeFn func(ctx context.Context, userId uuid.UUID) (dto.UserResponse, error)
}

// Me calls MeFn when set, otherwise returns UserResponse.
func (f FakeUserService) Me(ctx context.Context, userId uuid.UUID) (dto.UserResponse, error) {
	if f.MeFn != nil {
		return f.MeFn(ctx, userId)
	}
	return UserResponse(), nil
}

// NewFakeUserService returns a fake user service with default successful behavior.
func NewFakeUserService() *FakeUserService {
	return &FakeUserService{}
}

// UserResponse returns a successful user response fixture.
func UserResponse() dto.UserResponse {
	return dto.UserResponse{
		ID:          uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Username:    "testuser",
		Email:       "test@example.com",
		FirstName:   "Test",
		LastName:    "User",
		DateOfBirth: "2000-01-01",
	}
}
