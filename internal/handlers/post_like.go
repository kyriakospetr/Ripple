// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"Ripple/internal/dto"
	"Ripple/internal/helpers"
	"Ripple/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PostLikeHandler handles post-like requests.
type PostLikeHandler struct {
	s services.PostLikeServiceInterface
}

// NewPostLikeHandler creates and returns a new PostLikeHandler.
func NewPostLikeHandler(s services.PostLikeServiceInterface) *PostLikeHandler {
	return &PostLikeHandler{s: s}
}

// Create creates a post-like for the current user.
func (h *PostLikeHandler) Create(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}
	var req dto.PostLikeRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	err := h.s.Create(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

// CountPostById returns the likes count for the given post.
func (h *PostLikeHandler) CountPostById(c *gin.Context) {
	var req dto.PostLikeRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	count, err := h.s.CountByPostId(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.PostLikeCountResponse{LikesCount: count})
}

// Delete removes a post-like for the current user.
func (h *PostLikeHandler) Delete(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}
	var req dto.PostLikeRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	err := h.s.Delete(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
