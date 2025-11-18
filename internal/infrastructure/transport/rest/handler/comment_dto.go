package handler

type CreateCommentRequest struct {
	Comment string `json:"comment"`
}

type CreateCommentResponse struct {
	ID      string `json:"id"`
	PostID  string `json:"post_id"`
	Author  string `json:"author"`
	Content string `json:"content"`
}
