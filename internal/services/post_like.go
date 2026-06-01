// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/dto"
	db "Ripple/internal/models/generated"
	"Ripple/internal/repository"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PostLikeService handles post-like business operations.
type PostLikeService struct {
	r repository.PostLikeRepositoryInterface
}

// NewPostLikeService creates a PostLikeService with its dependencies.
func NewPostLikeService(r repository.PostLikeRepositoryInterface) *PostLikeService {
	return &PostLikeService{r: r}
}

// Create inserts a post-like for a user active user.
func (s *PostLikeService) Create(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error {
	_, err := s.r.Create(ctx, &db.CreatePostLikeParams{
		UserID: pgtype.UUID{Bytes: userID, Valid: true},
		PostID: pgtype.UUID{Bytes: req.PostID, Valid: true},
	})
	if err != nil {
		return err
	}
	return nil
}

// CountByPostId counts the likes for a given post.
func (s *PostLikeService) CountByPostId(ctx context.Context, req dto.PostLikeRequest) (int64, error) {
	count, err := s.r.CountByPostId(ctx, req.PostID)
	if err != nil {
		return count, err
	}
	return count, nil
}

// Delete removes a post-like for an active user.
func (s *PostLikeService) Delete(ctx context.Context, userID uuid.UUID, req dto.PostLikeRequest) error {
	err := s.r.Delete(ctx, &db.DeletePostLikeParams{
		UserID: pgtype.UUID{Bytes: userID, Valid: true},
		PostID: pgtype.UUID{Bytes: req.PostID, Valid: true},
	})
	if err != nil {
		return err
	}

	return nil
}
