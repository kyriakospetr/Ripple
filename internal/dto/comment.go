// Package dto defines data transfer objects for API requests and responses.
package dto

// CreateCommentRequest defines the structure for creating a new comment.
type CreateCommentRequest struct {
	Content  string  `json:"content" binding:"required,min=1,max=500"`
	PostID   string  `json:"post_id" binding:"required"`
	ParentID *string `json:"parent_id" binding:"omitempty"`
}

// UpdateCommentRequest defines the structure for updating an existing comment.
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=500"`
	PostID  string `json:"post_id" binding:"required"`
}

// DeleteCommentRequest defines the structure for deleting a comment.
type DeleteCommentRequest struct {
	PostID string `json:"post_id" binding:"required"`
}

// ListCommentsRequest is the query string for reading the comments.
type ListCommentsRequest struct {
	PostID string `form:"post_id" json:"post_id" binding:"required"`
	Limit  int32  `form:"limit" binding:"omitempty,min=1,max=50"`
	Cursor string `form:"cursor" binding:"omitempty"`
}

// ListRepliesRequest is the query string for reading comment replies.
type ListRepliesRequest struct {
	ParentID string `form:"parent_id" json:"parent_id" binding:"required"`
	Limit    int32  `form:"limit" binding:"omitempty,min=1,max=50"`
	Cursor   string `form:"cursor" binding:"omitempty"`
}

// CommentResponse represents the public view of a comment.
type CommentResponse struct {
	ID        string  `json:"id"`
	Content   string  `json:"content"`
	AuthorID  string  `json:"author_id"`
	PostID    string  `json:"post_id"`
	ParentID  *string `json:"parent_id,omitempty"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// CommentWithDetailsResponse represents a comment with aggregate counters.
type CommentWithDetailsResponse struct {
	ID           string  `json:"id"`
	Content      string  `json:"content"`
	AuthorID     string  `json:"author_id"`
	PostID       string  `json:"post_id"`
	ParentID     *string `json:"parent_id,omitempty"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
	LikesCount   int64   `json:"likes_count"`
	RepliesCount int64   `json:"replies_count"`
}

// CommentListResponse represents a page of comments and the cursor for the next page.
type CommentListResponse struct {
	Comments   []CommentWithDetailsResponse `json:"comments"`
	NextCursor string                       `json:"next_cursor,omitempty"`
}

// ReplyListResponse represents a page of replies and the cursor for the next page.
type ReplyListResponse struct {
	Replies    []CommentWithDetailsResponse `json:"replies"`
	NextCursor string                       `json:"next_cursor,omitempty"`
}
