// Package dto defines data transfer objects for API requests and responses.
package dto

// CreatePostRequest is the request body for creating a post.
type CreatePostRequest struct {
	Content  *string `json:"content" binding:"omitempty,max=280"`
	ImageKey *string `json:"image_key" binding:"omitempty"`
}

// PostImageUploadURLRequest is the request body for requesting a post image upload URL.
type PostImageUploadURLRequest struct {
	ContentType string `json:"content_type" binding:"required,oneof=image/jpeg image/png"`
}

// PostImageUploadURLResponse contains a temporary URL for uploading a post image.
type PostImageUploadURLResponse struct {
	UploadURL string `json:"upload_url"`
	ImageKey  string `json:"image_key"`
}

// ListPostsRequest is the query string for reading the published posts feed.
type ListPostsRequest struct {
	Limit  int32  `form:"limit" binding:"omitempty,min=1,max=50"`
	Cursor string `form:"cursor" binding:"omitempty"`
}

// PostResponse represents post data returned by the API.
type PostResponse struct {
	ID        string `json:"id"`
	Content   string `json:"content,omitempty"`
	ImageKey  string `json:"image_key,omitempty"`
	ImageURL  string `json:"image_url,omitempty"`
	CreatorID string `json:"creator_id"`
	CreatedAt string `json:"created_at"`
}

// PostWithDetailsResponse represents post data returned by the API with like and comment count.
type PostWithDetailsResponse struct {
	ID            string `json:"id"`
	Content       string `json:"content,omitempty"`
	ImageKey      string `json:"image_key,omitempty"`
	ImageURL      string `json:"image_url,omitempty"`
	CreatorID     string `json:"creator_id"`
	CreatedAt     string `json:"created_at"`
	LikesCount    int64  `json:"likes_count"`
	CommentsCount int64  `json:"comments_count"`
}

// PostFeedResponse represents a page of posts and the cursor for the next page.
type PostFeedResponse struct {
	Posts      []PostWithDetailsResponse `json:"posts"`
	NextCursor string                    `json:"next_cursor,omitempty"`
}
