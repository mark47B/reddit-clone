package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/middlewares"
)

type CommentHandler struct {
	ps *usecase.PostService
}

func NewCommentHandler(ps *usecase.PostService) *CommentHandler {
	return &CommentHandler{ps: ps}
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middlewares.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"message": "unauthorized"}`, http.StatusUnauthorized)
		return
	}

	postID := chi.URLParam(r, "postId")
	if postID == "" {
		http.Error(w, `{"message": "post ID is required"}`, http.StatusBadRequest)
		return
	}

	var req CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"message": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Comment == "" {
		http.Error(w, `{"message": "content is required"}`, http.StatusBadRequest)
		return
	}
	comment := entity.NewPostComment(entity.CommentAuthor{
		ID:       user.ID,
		Username: user.Username,
	}, req.Comment)

	post, err := h.ps.CreateComment(r.Context(), postID, comment)
	if err != nil {
		switch err {
		case repository.ErrPostNotFound:
			http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		default:
			http.Error(w, `{"message": "internal server error"}`, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(post); err != nil {
		http.Error(w, `{"message": "failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Получаем пользователя из контекста
	user, ok := middlewares.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"message": "unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// Получаем ID поста и комментария из URL параметров
	postID := chi.URLParam(r, "postId")
	commentID := chi.URLParam(r, "commentId")

	if postID == "" || commentID == "" {
		http.Error(w, `{"message": "post ID and comment ID are required"}`, http.StatusBadRequest)
		return
	}

	// Удаляем комментарий через use case
	post, err := h.ps.DeleteComment(r.Context(), postID, commentID, user.ID)
	if err != nil {
		log.Println(err.Error())
		// Обработка различных ошибок
		switch err {
		case repository.ErrPostNotFound:
			http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		case entity.ErrCommentNotFound:
			http.Error(w, `{"message": "comment not found"}`, http.StatusNotFound)
		case entity.ErrForbidden:
			http.Error(w, `{"message": "forbidden: you can only delete your own comments"}`, http.StatusForbidden)
		default:
			http.Error(w, `{"message": "internal server error"}`, http.StatusInternalServerError)
		}
		return
	}

	// Успешный ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}
