// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"Ripple/internal/dto"
	"Ripple/internal/helpers"
	"Ripple/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserProfileHandler handles current-user profile requests.
type UserProfileHandler struct {
	userProfileService services.UserProfileServiceInterface
}

// NewUserProfileHandler creates and returns a new UserProfileHandler.
func NewUserProfileHandler(userProfileService services.UserProfileServiceInterface) *UserProfileHandler {
	return &UserProfileHandler{
		userProfileService: userProfileService,
	}
}

// Create creates the current user's profile.
func (h *UserProfileHandler) Create(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.UserBioRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	profile, err := h.userProfileService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, profile)
}

// Get returns the current user's profile.
func (h *UserProfileHandler) Get(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	profile, err := h.userProfileService.Get(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, profile)
}

// Update changes the current user's profile.
func (h *UserProfileHandler) Update(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateUserProfileRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	profile, err := h.userProfileService.Update(c.Request.Context(), userID, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, profile)
}

// CreateAvatarUploadURL returns a temporary URL for uploading the current user's avatar.
func (h *UserProfileHandler) CreateAvatarUploadURL(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}

	var req dto.AvatarUploadURLRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	res, err := h.userProfileService.CreateAvatarUploadURL(c.Request.Context(), userID, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}
