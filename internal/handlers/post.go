// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"Ripple/internal/dto"
	"Ripple/internal/helpers"
	"Ripple/internal/services"
	"Ripple/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PostHandler handles post requests.
type PostHandler struct {
	postService services.PostServiceInterface
}

// NewPostHandler creates and returns a new PostHandler.
func NewPostHandler(postService services.PostServiceInterface) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// Create creates a post for the current user.
func (h *PostHandler) Create(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.CreatePostRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	post, err := h.postService.Create(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, post)
}

// ListPublished returns published posts in feed order.
func (h *PostHandler) ListPublished(c *gin.Context) {
	var req dto.ListPostsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": utils.FormatValidationError(err)})
		return
	}

	feed, err := h.postService.ListPublished(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, feed)
}

// CreateImageUploadURL returns a temporary URL for uploading a post image.
func (h *PostHandler) CreateImageUploadURL(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.PostImageUploadURLRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	res, err := h.postService.CreatePostImageUploadURL(c.Request.Context(), userID, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}
