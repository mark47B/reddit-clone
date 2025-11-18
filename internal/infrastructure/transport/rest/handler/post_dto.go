package handler

import (
	"time"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type PostDetailResponse struct {
	ID               string               `json:"id"`
	Title            string               `json:"title"`
	URL              string               `json:"url,omitempty"`
	Author           entity.PostAuthor    `json:"author"`
	Category         entity.Category      `json:"category"`
	Created          time.Time            `json:"created"`
	Views            int                  `json:"views"`
	Type             entity.PostType      `json:"type"`
	Text             string               `json:"text"`
	Score            int                  `json:"score"`
	UpvotePercentage int                  `json:"upvotePercentage"`
	Votes            []entity.PostVote    `json:"votes"`
	Comments         []entity.PostComment `json:"comments"`
}

type CreatePostRequest struct {
	Title    string          `json:"title"`
	URL      string          `json:"url,omitempty"`
	Category entity.Category `json:"category"`
	Type     entity.PostType `json:"type"`
	Text     string          `json:"text,omitempty"`
}
