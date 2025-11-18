package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/middlewares"
)

type PostHandler struct {
	ps *usecase.PostService
}

func NewPostHandler(ps *usecase.PostService) PostHandler {
	return PostHandler{ps: ps}
}

func postCreateRequestToDomain(uc entity.UserClaims, r *http.Request) (*entity.Post, error) {
	var req CreatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("error decode body to post: %w", err)
	}

	post := entity.NewPost(req.Title, entity.PostAuthor{ID: uc.ID, Username: uc.Username}, req.Category, req.Type, req.Text, req.URL)

	return post, nil
}

func domainToPostsResponse(p *entity.Post) PostDetailResponse {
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
		Score:            len(p.Votes),
		UpvotePercentage: p.CalcUpvotePercentage(),
		Votes:            p.Votes,
		Comments:         p.Comments,
	}
}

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

	respBody := domainToPostsResponse(newPost)
	json.NewEncoder(w).Encode(respBody)
}

func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.ps.List(ctx)
	if err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	dto := make([]PostDetailResponse, 0, len(posts))
	for _, p := range posts {
		dto = append(dto, domainToPostsResponse(&p))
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

	dto := make([]PostDetailResponse, 0, len(posts))
	for _, p := range posts {
		dto = append(dto, domainToPostsResponse(&p))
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
	respBody := domainToPostsResponse(&post)
	json.NewEncoder(w).Encode(respBody)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postID := chi.URLParam(r, "postId")

	userCtx, ok := middlewares.GetUser(ctx)
	if !ok {
		http.Error(w, `{"message": "auth error"}`, http.StatusUnauthorized)
		return
	}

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
	h.handleVote(w, r, entity.VoteUn)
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
	case entity.VoteUn:
		err = h.ps.Unvote(ctx, postID, userCtx.ID)
	}

	if err != nil {
		log.Printf("Error processing vote: %v", err)
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	updatedPost, err := h.ps.GetByID(ctx, postID)
	if err != nil {
		http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	respBody := domainToPostsResponse(&updatedPost)
	json.NewEncoder(w).Encode(respBody)
}

func (h *PostHandler) GetByUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userLogin := chi.URLParam(r, "userLogin")

	posts, err := h.ps.GetByUsername(ctx, userLogin)
	if err != nil {
		log.Printf("Error getting posts by user: %v", err)
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}

	dto := make([]PostDetailResponse, 0, len(posts))
	for _, p := range posts {
		dto = append(dto, domainToPostsResponse(&p))
	}
	fmt.Println(dto)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto)
}
