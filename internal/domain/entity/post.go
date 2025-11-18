package entity

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type VoteType string

const (
	VoteUp   VoteType = "upvote"
	VoteDown VoteType = "downvote"
	VoteUn   VoteType = "unvote"
)

func (vt VoteType) GetInt() int {
	switch vt {
	case VoteUp:
		return 1
	case VoteDown:
		return -1
	default:
		return 0
	}
}

type Category = string

type PostAuthor struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type PostVote struct {
	UserID string `json:"user"`
	Vote   int    `json:"vote"`
}

type PostType = string

const (
	PostTypeText PostType = "text"
	PostTypeLink PostType = "link"
)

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

	// Мьютексы для конкурентного доступа
	muVotes    sync.RWMutex
	muComments sync.RWMutex
	muViews    sync.RWMutex
}

// NewPost создает новый пост с автоматической генерацией ID и установкой значений по умолчанию
func NewPost(title string, author PostAuthor, category Category, postType PostType, content string, url string) *Post {
	now := time.Now()

	post := &Post{
		ID:               PostID(uuid.New().String()),
		Title:            title,
		Author:           author,
		Category:         category,
		Type:             postType,
		Created:          now,
		Votes:            make([]PostVote, 0),
		Comments:         make([]PostComment, 0),
		Views:            0,
		UpvotePercentage: 0,
	}

	// Устанавливаем контент в зависимости от типа поста
	switch postType {
	case PostTypeText:
		post.Text = content
		post.URL = ""
	case PostTypeLink:
		post.URL = url
		post.Text = ""
	default:
		post.Text = content
		post.URL = url
	}

	return post
}

// NewTextPost создает текстовый пост
func NewTextPost(title string, author PostAuthor, category Category, text string) *Post {
	return NewPost(title, author, category, PostTypeText, text, "")
}

// NewLinkPost создает пост-ссылку
func NewLinkPost(title string, author PostAuthor, category Category, url string) *Post {
	return NewPost(title, author, category, PostTypeLink, "", url)
}

func (p *Post) DeleteComment(commentID string) error {
	p.muComments.Lock()
	defer p.muComments.Unlock()

	for i, comment := range p.Comments {
		if comment.CommentID == commentID {
			// Удаляем комментарий из слайса
			p.Comments = append(p.Comments[:i], p.Comments[i+1:]...)
			return nil
		}
	}
	return errors.New("comment not found")
}

// AddVote добавляет или обновляет голос пользователя
func (p *Post) AddVote(userID string, voteType VoteType) {
	p.muVotes.Lock()
	defer p.muVotes.Unlock()

	// Сначала ищем существующий голос пользователя
	for i, existingVote := range p.Votes {
		if existingVote.UserID == userID {
			// Если голос уже существует, обновляем его
			if voteType == VoteUn {
				// Удаляем голос при unvote
				p.Votes = append(p.Votes[:i], p.Votes[i+1:]...)
			} else {
				// Обновляем существующий голос
				p.Votes[i].Vote = voteType.GetInt()
			}
			p.updateUpvotePercentage()
			return
		}
	}

	// Если голос не найден и это не unvote, добавляем новый
	if voteType != VoteUn {
		newVote := PostVote{
			UserID: userID,
			Vote:   voteType.GetInt(),
		}
		p.Votes = append(p.Votes, newVote)
		p.updateUpvotePercentage()
	}
}

func (p *Post) updateUpvotePercentage() {
	p.UpvotePercentage = p.calcUpvotePercentage()
}

func (p *Post) SumVotes() int {
	p.muVotes.RLock()
	defer p.muVotes.RUnlock()

	return p.sumVotes()
}

func (p *Post) sumVotes() int {
	sum := 0
	if len(p.Votes) > 0 {
		for _, v := range p.Votes {
			sum += v.Vote
		}
	}
	return sum
}

func (p *Post) CalcUpvotePercentage() int {
	p.muVotes.RLock()
	defer p.muVotes.RUnlock()
	return p.calcUpvotePercentage()
}

func (p *Post) calcUpvotePercentage() int {
	totalVotes := len(p.Votes)
	if totalVotes == 0 {
		return 0
	}

	upVotes := 0
	for _, v := range p.Votes {
		if v.Vote > 0 {
			upVotes++
		}
	}

	return (upVotes * 100) / totalVotes
}

func (p *Post) AddComment(comment PostComment) {
	p.muComments.Lock()
	defer p.muComments.Unlock()

	p.Comments = append(p.Comments, comment)
}

func (p *Post) GetCommentByID(commentID string) (*PostComment, error) {
	p.muComments.RLock()
	defer p.muComments.RUnlock()

	for _, comment := range p.Comments {
		if comment.CommentID == commentID {
			commentCopy := comment
			return &commentCopy, nil
		}
	}
	return nil, errors.New("comment not found")
}

func (p *Post) GetComments() []PostComment {
	p.muComments.RLock()
	defer p.muComments.RUnlock()

	comments := make([]PostComment, len(p.Comments))
	copy(comments, p.Comments)
	return comments
}

func (p *Post) GetVotes() []PostVote {
	p.muVotes.RLock()
	defer p.muVotes.RUnlock()

	votes := make([]PostVote, len(p.Votes))
	copy(votes, p.Votes)
	return votes
}

func (p *Post) GetUserVote(userID string) (int, bool) {
	p.muVotes.RLock()
	defer p.muVotes.RUnlock()

	for _, vote := range p.Votes {
		if vote.UserID == userID {
			return vote.Vote, true
		}
	}
	return 0, false
}

func (p *Post) IncrementViews() {
	p.muViews.Lock()
	defer p.muViews.Unlock()

	p.Views++
}

func (p *Post) GetViews() int {
	p.muViews.RLock()
	defer p.muViews.RUnlock()

	return p.Views
}

func (p *Post) UpdateText(newText string) {
	p.muComments.Lock()
	defer p.muComments.Unlock()

	p.Text = newText
}

func (p *Post) GetText() string {
	p.muComments.RLock()
	defer p.muComments.RUnlock()

	return p.Text
}

func (p *Post) GetAuthor() PostAuthor {
	return p.Author
}

func (p *Post) GetCreated() time.Time {
	return p.Created
}

func (p *Post) GetCommentsCount() int {
	p.muComments.RLock()
	defer p.muComments.RUnlock()

	return len(p.Comments)
}

func NewComment(author CommentAuthor, body string) PostComment {
	return PostComment{
		CommentID: uuid.New().String(),
		Author:    author,
		Body:      body,
		Created:   time.Now(),
	}
}

func (p *Post) Validate() error {
	if p.Title == "" {
		return errors.New("post title cannot be empty")
	}
	if p.Author.ID == "" || p.Author.Username == "" {
		return errors.New("post author must be specified")
	}
	if p.Category == "" {
		return errors.New("post category cannot be empty")
	}

	switch p.Type {
	case PostTypeText:
		if p.Text == "" {
			return errors.New("text post must have content")
		}
	case PostTypeLink:
		if p.URL == "" {
			return errors.New("link post must have URL")
		}
	default:
		return errors.New("invalid post type")
	}

	return nil
}
