// Package dto defines data transfer objects for API requests and responses.
package dto

// UserBioRequest is the request body for requesting a bio.
type UserBioRequest struct {
	Bio string `json:"bio" binding:"omitempty,max=160"`
}

// UpdateUserProfileRequest is the request body for changing profile fields.
type UpdateUserProfileRequest struct {
	Bio       *string `json:"bio" binding:"omitempty,max=160"`
	AvatarKey *string `json:"avatar_key" binding:"omitempty"`
}

// UserProfileResponse represents user profile data returned by the API.
type UserProfileResponse struct {
	UserID    string `json:"user_id"`
	AvatarKey string `json:"avatar_key,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Bio       string `json:"bio,omitempty"`
}

// AvatarUploadURLRequest is the request body for requesting an avatar upload URL.
type AvatarUploadURLRequest struct {
	ContentType string `json:"content_type" binding:"required,oneof=image/jpeg image/png image/webp"`
}

// AvatarUploadURLResponse contains a temporary URL for uploading an avatar.
type AvatarUploadURLResponse struct {
	UploadURL string `json:"upload_url"`
	AvatarKey string `json:"avatar_key"`
}
