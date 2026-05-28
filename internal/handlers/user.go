// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"Ripple/internal/helpers"
	"Ripple/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHandler handles authentication-related HTTP requests.
type UserHandler struct {
	userService services.UserServiceInterface
}

// NewUserHandler creates and returns a new UserHandler.
func NewUserHandler(userService services.UserServiceInterface) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Me returns the current user.
func (us *UserHandler) Me(c *gin.Context) {
	userID, ok := helpers.GetUserID(c)
	if !ok {
		return
	}
	user, err := us.userService.Me(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, user)
}
