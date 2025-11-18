package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/middlewares"
)

type PostHandler struct {
	ps usecase.PostService
}

func NewPostHandler(ps usecase.PostService) PostHandler {
	return PostHandler{ps: ps}
}

// DTO structures
type ListPostsResponse struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	Author           entity.PostAuthor `json:"author"`
	Category         entity.Category   `json:"category"`
	Created          time.Time         `json:"created"`
	Views            int               `json:"views"`
	Type             entity.PostType   `json:"type"`
	UpvotePercentage int               `json:"upvotePercentage"`
	Votes            []entity.PostVote `json:"votes"`
	Comments         []entity.Comment  `json:"comments"`
}

type PostDetailResponse struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	URL              string            `json:"url,omitempty"`
	Author           entity.PostAuthor `json:"author"`
	Category         entity.Category   `json:"category"`
	Created          time.Time         `json:"created"`
	Views            int               `json:"views"`
	Type             entity.PostType   `json:"type"`
	Text             string            `json:"text"`
	UpvotePercentage int               `json:"upvotePercentage"`
	Votes            []entity.PostVote `json:"votes"`
	Comments         []entity.Comment  `json:"comments"`
}

type CreatePostRequest struct {
	Title    string          `json:"title"`
	URL      string          `json:"url,omitempty"`
	Category entity.Category `json:"category"`
	Type     entity.PostType `json:"type"`
	Text     string          `json:"text,omitempty"`
}

// Helper functions
func postCreateRequestToDomain(uc entity.UserClaims, r *http.Request) (*entity.Post, error) {
	var req CreatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("error decode body to post: %w", err)
	}

	post := &entity.Post{
		ID:       uuid.NewString(),
		Title:    req.Title,
		URL:      req.URL,
		Author:   entity.PostAuthor{ID: uc.ID, Username: uc.Username},
		Category: req.Category,
		Type:     req.Type,
		Text:     req.Text,
		Votes:    []entity.PostVote{},
		Comments: []entity.Comment{},
		Created:  time.Now(),
		Views:    0,
	}

	return post, nil
}

func domainToPostsResponse(p entity.Post) ListPostsResponse {
	return ListPostsResponse{
		ID:               p.ID,
		Title:            p.Title,
		Author:           p.Author,
		Category:         p.Category,
		Created:          p.Created,
		Views:            p.Views,
		Type:             p.Type,
		UpvotePercentage: p.CalculateUpvotePercentage(),
		Votes:            p.Votes,
		Comments:         p.Comments,
	}
}

func domainToPostDetailResponse(p entity.Post) PostDetailResponse {
	return PostDetailResponse{
		ID:               p.ID,
		Title:            p.Title,
		URL:              p.URL,
		Author:           p.Author,
		Category:         p.Category,
		Created:          p.Created,
		Views:            p.Views,
		Type:             p.Type,
		Text:             p.Text,
		UpvotePercentage: p.CalculateUpvotePercentage(),
		Votes:            p.Votes,
		Comments:         p.Comments,
	}
}

// Handler methods
func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userCtx, ok := middlewares.GetUser(ctx)
	if !ok {
		http.Error(w, `{"message": "auth error"}`, http.StatusUnauthorized)
		return
	}

	newPost, err := postCreateRequestToDomain(userCtx, r)
	if err != nil {
		http.Error(w, `{"message": "invalid query"}`, http.StatusBadRequest)
		return
	}

	if err := h.ps.CreatePost(ctx, *newPost); err != nil {
		log.Println(err.Error())
		http.Error(w, `{"message": "internal service error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "post created",
		"post":    domainToPostDetailResponse(*newPost),
	})
}

func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.ps.List(ctx)
	if err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	dto := make([]ListPostsResponse, 0, len(posts))
	for _, p := range posts {
		dto = append(dto, domainToPostsResponse(p))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto)
}

func (h *PostHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	categoryName := chi.URLParam(r, "categoryName")

	posts, err := h.ps.GetByCategory(ctx, categoryName)
	if err != nil {
		log.Printf("Error getting posts by category: %v", err)
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	dto := make([]ListPostsResponse, 0, len(posts))
	for _, p := range posts {
		dto = append(dto, domainToPostsResponse(p))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postID := chi.URLParam(r, "postId")

	post, err := h.ps.GetByID(ctx, postID)
	if err != nil {
		log.Printf("Error getting post by ID: %v", err)
		http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		return
	}

	// Increment views
	if err := h.ps.IncrementViews(ctx, postID); err != nil {
		log.Printf("Error incrementing views: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(domainToPostDetailResponse(post))
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postID := chi.URLParam(r, "postId")

	userCtx, ok := middlewares.GetUser(ctx)
	if !ok {
		http.Error(w, `{"message": "auth error"}`, http.StatusUnauthorized)
		return
	}

	// Check if user owns the post
	post, err := h.ps.GetByID(ctx, postID)
	if err != nil {
		http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		return
	}

	if post.Author.ID != userCtx.ID {
		http.Error(w, `{"message": "forbidden"}`, http.StatusForbidden)
		return
	}

	if err := h.ps.DeletePost(ctx, postID); err != nil {
		log.Printf("Error deleting post: %v", err)
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "post deleted"})
}

func (h *PostHandler) Upvote(w http.ResponseWriter, r *http.Request) {
	h.handleVote(w, r, entity.VoteUp)
}

func (h *PostHandler) Downvote(w http.ResponseWriter, r *http.Request) {
	h.handleVote(w, r, entity.VoteDown)
}

func (h *PostHandler) Unvote(w http.ResponseWriter, r *http.Request) {
	h.handleVote(w, r, entity.VoteNone)
}

func (h *PostHandler) handleVote(w http.ResponseWriter, r *http.Request, voteType entity.VoteType) {
	ctx := r.Context()
	postID := chi.URLParam(r, "postId")

	userCtx, ok := middlewares.GetUser(ctx)
	if !ok {
		http.Error(w, `{"message": "auth error"}`, http.StatusUnauthorized)
		return
	}

	var err error
	switch voteType {
	case entity.VoteUp:
		err = h.ps.Upvote(ctx, postID, userCtx.ID)
	case entity.VoteDown:
		err = h.ps.Downvote(ctx, postID, userCtx.ID)
	case entity.VoteNone:
		err = h.ps.Unvote(ctx, postID, userCtx.ID)
	}

	if err != nil {
		log.Printf("Error processing vote: %v", err)
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	// Return updated post
	post, err := h.ps.GetByID(ctx, postID)
	if err != nil {
		http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(domainToPostDetailResponse(post))
}
