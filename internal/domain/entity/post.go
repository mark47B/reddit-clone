package entity

import (
	"time"
)

type VoteType = int

const (
	VoteUp   VoteType = 1
	VoteDown VoteType = -1
	VoteNone VoteType = 0
)

type Category = string

type PostAuthor struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type PostVote struct {
	UserID string `json:"user"`
	Vote   int    `json:"vote"`
}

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

type PostType = string
type PostID = string

type Post struct {
	ID               PostID        `json:"id"`
	Title            string        `json:"title"`
	URL              string        `json:"url,omitempty"`
	Author           PostAuthor    `json:"author"`
	Category         Category      `json:"category"`
	Votes            []PostVote    `json:"votes"`
	Comments         []PostComment `json:"comments"`
	Created          time.Time     `json:"created"`
	Views            int           `json:"views"`
	Type             PostType      `json:"type"`
	Text             string        `json:"text"`
	UpvotePercentage int           `json:"upvotePercentage"`
}

func (p *Post) SumVotes() int {
	sum := 0
	if len(p.Votes) > 0 {
		for _, v := range p.Votes {
			sum += v.Vote
		}
	}
	return sum
}

func (p *Post) CalcUpvotePercentage() int {
	totalVotes := len(p.Votes)
	if totalVotes == 0 {
		return totalVotes
	}
	upVotes := 0
	for _, v := range p.Votes {
		if v.Vote > 0 {
			upVotes += v.Vote
		}
	}
	return upVotes / totalVotes
}

// func NewPost() Post {
// 	return Post{
// 		ID: uuid.NewString(),
// 		Title: ,
// 	}
// }
