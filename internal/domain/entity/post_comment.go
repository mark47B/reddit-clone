package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrCommentNotFound = errors.New("error comment not found")

type CommentAuthor struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type PostComment struct {
	CommentID string        `json:"id"`
	Author    CommentAuthor `json:"author"`
	Body      string        `json:"body"`
	Created   time.Time     `json:"created"`
}

func NewPostComment(author CommentAuthor, text string) PostComment {
	return PostComment{
		CommentID: uuid.NewString(),
		Author:    author,
		Body:      text,
		Created:   time.Now(),
	}
}
