package handlers

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/dto"
	"Ripple/internal/testutil"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserHandler_Me(t *testing.T) {
	// Arrange
	userService := testutil.NewFakeUserService()
	handler := NewUserHandler(userService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()
	want := testutil.UserResponse()
	want.ID = userID
	var requestedUserID uuid.UUID

	userService.MeFn = func(ctx context.Context, id uuid.UUID) (dto.UserResponse, error) {
		requestedUserID = id
		return want, nil
	}

	router.GET("/me", func(c *gin.Context) {
		c.Set("user_id", userID.String())
		handler.Me(c)
	})

	// Act
	rec := testutil.PerformRequest(router, http.MethodGet, "/me", nil)

	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, userID, requestedUserID)

	var body dto.UserResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, want, body)
}

func TestUserHandler_Me_UserNotFound(t *testing.T) {
	// Arrange
	userService := testutil.NewFakeUserService()
	handler := NewUserHandler(userService)
	router := testutil.NewHandlerTestRouter()
	userID := uuid.New()

	userService.MeFn = func(ctx context.Context, id uuid.UUID) (dto.UserResponse, error) {
		return dto.UserResponse{}, apperrors.NewUnauthorized("unauthorized")
	}

	router.GET("/me", func(c *gin.Context) {
		c.Set("user_id", userID.String())
		handler.Me(c)
	})

	// Act
	rec := testutil.PerformRequest(router, http.MethodGet, "/me", nil)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"error":"unauthorized"}`, rec.Body.String())
}
