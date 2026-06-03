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

// CommentHandler handles comment requests.
type CommentHandler struct {
	s services.CommentServiceInterface
}

// NewCommentHandler creates and returns a new CommentHandler.
func NewCommentHandler(commentService services.CommentServiceInterface) *CommentHandler {
	return &CommentHandler{s: commentService}
}

// Create creates a comment for the current user.
func (h *CommentHandler) Create(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.CreateCommentRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	comment, err := h.s.Create(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, comment)
}

// Edit updates a comment for the current user.
func (h *CommentHandler) Edit(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateCommentRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	comment, err := h.s.Edit(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, comment)
}

// Delete removes a comment for the current user.
func (h *CommentHandler) Delete(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.DeleteCommentRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	comment, err := h.s.Delete(c.Request.Context(), userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, comment)
}

// ListByPostID returns top-level comments for a post.
func (h *CommentHandler) ListByPostID(c *gin.Context) {
	var req dto.ListCommentsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": utils.FormatValidationError(err)})
		return
	}

	comments, err := h.s.ListByPostID(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, comments)
}

// ListByParentID returns replies for a parent comment.
func (h *CommentHandler) ListByParentID(c *gin.Context) {
	var req dto.ListRepliesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": utils.FormatValidationError(err)})
		return
	}

	replies, err := h.s.ListByParentID(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, replies)
}
