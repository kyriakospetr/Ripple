// Package dto defines data transfer objects for API requests and responses.
package dto

import "github.com/google/uuid"

// PostLikeRequest is the request body for creating-counting-deleting a post.
type PostLikeRequest struct {
	PostID uuid.UUID `json:"post_id" binding:"required"`
}

// PostLikeCountResponse is returned when reading the like count for a post.
type PostLikeCountResponse struct {
	LikesCount int64 `json:"likes_count"`
}
