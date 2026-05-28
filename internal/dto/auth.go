// Package dto defines data transfer objects for API requests and responses.
package dto

// SignUpRequest is the request body for creating a new account.
type SignUpRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=15"`
	Email       string `json:"email" binding:"required,email"`
	FirstName   string `json:"first_name" binding:"required,min=3,max=64"`
	LastName    string `json:"last_name"  binding:"required,min=3,max=64"`
	DateOfBirth string `json:"date_of_birth" binding:"required,datetime=2006-01-02"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
}

// SignInRequest is the request body for authenticating an existing user.
type SignInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse carries a user plus the raw token pair used internally by handlers.
type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

// AuthWithCookiesResponse is returned when auth tokens are stored in cookies.
type AuthWithCookiesResponse struct {
	User UserResponse `json:"user"`
}
