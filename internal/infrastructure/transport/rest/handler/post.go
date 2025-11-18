package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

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

func postCreateRequestToDomain(uc entity.UserClaims, r *http.Request) (*entity.Post, error) {
	var post entity.Post

	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		return nil, fmt.Errorf("error decode body to post")
	}
	post.ID = uuid.NewString()
	// Title            string      `json:"title"`
	// URL              string      `json:"url,omitempty"`
	post.Author = entity.PostAuthor{
		ID:       uc.ID,
		Username: uc.Username,
	}
	// Category         Category    `json:"category"`
	post.Votes = []entity.PostVote{}
	post.Comments = []entity.PostComment{}
	post.Created = time.Now()
	post.Views = 0
	// Type             PostType    `json:"type"`
	// Text             string      `json:"text"`
	// UpvotePercentage int         `json:"upvotePercentage"`

	return &post, nil
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userCtx, ok := middlewares.GetUser(ctx)
	if !ok {
		http.Error(w, `{"message": "auth error"}`, http.StatusUnauthorized)
	}

	newPost, err := postCreateRequestToDomain(userCtx, r)
	if err != nil {
		http.Error(w, `{"message": "invalid query"}`, http.StatusBadRequest)
	}

	if err := h.ps.CreatePost(ctx, *newPost); err != nil {
		log.Println(err.Error())
		http.Error(w, `{"message": "internal service error"}`, http.StatusInternalServerError)
	}

	w.Header().Set("ContentType", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "post created"}`))
}

func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.ps.List(ctx)
	if err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}
	dto := []ListPostsResponce{}
	for _, p := range posts {
		dto = append(dto, domainToPostsResponce(p))
	}

	if err := json.NewEncoder(w).Encode(dto); err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("ContentType", "application/json")
	w.WriteHeader(http.StatusOK)
}

func (h *PostHandler) GetByUUID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.ps.List(ctx)
	if err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}
	dto := []ListPostsResponce{}
	for _, p := range posts {
		dto = append(dto, domainToPostsResponce(p))
	}

	if err := json.NewEncoder(w).Encode(dto); err != nil {
		http.Error(w, `{"message": "server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("ContentType", "application/json")
	w.WriteHeader(http.StatusOK)
}
