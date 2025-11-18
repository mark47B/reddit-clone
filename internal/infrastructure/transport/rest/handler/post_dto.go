package handler

import (
	"time"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type ListPostsResponce struct {
	ID               string               `json:"id"`
	Title            string               `json:"title"`
	Content          string               `json:"content"`
	Author           entity.PostAuthor    `json:"author"`
	Category         string               `json:"category"`
	Votes            int                  `json:"votes"`
	UpvotePercentage int                  `json:"upvotePercentage"`
	CommentsCount    int                  `json:"comments_count"`
	Comments         []entity.PostComment `json:"comments"`
	CreatedAt        time.Time            `json:"created_at"`
	Views            int                  `json:"views"`
	Type             string               `json:"type"`
}

func domainToPostsResponce(p entity.Post) ListPostsResponce {
	return ListPostsResponce{
		ID:               p.ID,
		Title:            p.Title,
		Content:          p.Text,
		Author:           p.Author,
		Category:         p.Category,
		Votes:            p.SumVotes(),
		UpvotePercentage: p.CalcUpvotePercentage(),
		CommentsCount:    len(p.Comments),
		Comments:         p.Comments,
		CreatedAt:        p.Created,
		Views:            p.Views,
		Type:             p.Type,
	}
}
