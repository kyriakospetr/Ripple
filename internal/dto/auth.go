// Package dto defines data transfer objects for API requests and responses.
package dto

type SignUpRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=15"`
	Email       string `json:"email" binding:"required,email"`
	FirstName   string `json:"first_name" binding:"required,min=3,max=64"`
	LastName    string `json:"last_name"  binding:"required,min=3,max=64"`
	DateOfBirth string `json:"date_of_birth" binding:"required,datetime=2006-01-02"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
}

type SignInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type AuthWithCookiesResponse struct {
	User UserResponse `json:"user"`
}
