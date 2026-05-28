package repository

import (
	"context"

	db "Ripple/internal/models/generated"

	"github.com/google/uuid"
)

type UserRepositoryInterface interface {
	Create(ctx context.Context, arg *db.CreateUserParams) (db.User, error)
	GetActiveByID(ctx context.Context, id uuid.UUID) (db.User, error)
	GetByUsername(ctx context.Context, username string) (db.User, error)
	GetByEmail(ctx context.Context, email string) (db.User, error)
}
