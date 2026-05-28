// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"Ripple/internal/dto"
	"Ripple/internal/helpers"
	"Ripple/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication-related HTTP requests.
type AuthHandler struct {
	authService services.AuthServiceInterface
	cfg         *config.JWTConfig
}

// NewAuthHandler creates and returns a new AuthHandler.
func NewAuthHandler(authService services.AuthServiceInterface, cfg *config.JWTConfig) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
	}
}

// SignUp handles user registration requests.
func (ah *AuthHandler) SignUp(c *gin.Context) {
	var req dto.SignUpRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	res, err := ah.authService.SignUp(c.Request.Context(), &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	setAuthCookies(c, ah.cfg, res.AccessToken, res.RefreshToken)
	c.JSON(http.StatusCreated, dto.AuthWithCookiesResponse{User: res.User})
}

// SignIn handles user authentication requests.
func (ah *AuthHandler) SignIn(c *gin.Context) {
	var req dto.SignInRequest
	if !helpers.BindJSON(c, &req) {
		return
	}

	res, err := ah.authService.SignIn(c.Request.Context(), &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	setAuthCookies(c, ah.cfg, res.AccessToken, res.RefreshToken)
	c.JSON(http.StatusOK, dto.AuthWithCookiesResponse{User: res.User})
}

// SignOut handles user sign-out requests.
func (ah *AuthHandler) SignOut(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		_ = c.Error(apperrors.NewUnauthorized("Missing refresh token"))
		return
	}

	if err := ah.authService.SignOut(c.Request.Context(), refreshToken); err != nil {
		_ = c.Error(err)
		return
	}

	clearAuthCookies(c)
	c.Status(http.StatusNoContent)
}

// RefreshToken handles token refresh requests.
func (ah *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		_ = c.Error(apperrors.NewUnauthorized("Missing refresh token"))
		return
	}

	res, err := ah.authService.RefreshToken(c.Request.Context(), refreshToken)
	if err != nil {
		_ = c.Error(err)
		return
	}

	setAuthCookies(c, ah.cfg, res.AccessToken, res.RefreshToken)
	c.JSON(http.StatusOK, dto.AuthWithCookiesResponse{User: res.User})
}

// setAuthCookies sets cookies to user
func setAuthCookies(c *gin.Context, cfg *config.JWTConfig, accessToken, refreshToken string) {
	secure := gin.Mode() == gin.ReleaseMode
	c.SetCookie("access_token", accessToken, int(cfg.AccessTokenExpiresIn.Seconds()), "/", "", secure, true)
	c.SetCookie("refresh_token", refreshToken, int(cfg.RefreshTokenExpiresIn.Seconds()), "/", "", secure, true)
}

// clearAuthCookies removes all auth cookies
func clearAuthCookies(c *gin.Context) {
	secure := gin.Mode() == gin.ReleaseMode
	c.SetCookie("access_token", "", -1, "/", "", secure, true)
	c.SetCookie("refresh_token", "", -1, "/", "", secure, true)
}
