package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *usecase.AuthService
	logger      *zap.SugaredLogger
}

func NewAuthHandler(as *usecase.AuthService) *AuthHandler {
	return &AuthHandler{authService: as}
}

func registerRequestToDomain(r *http.Request) (*entity.User, error) {
	var rReq RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&rReq); err != nil {
		return nil, fmt.Errorf(`{"message": "invailid request"}`)
	}

	return entity.NewUser(rReq.Password, rReq.Username), nil

}

func (h *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	ctx, done := context.WithTimeout(r.Context(), time.Second)
	defer done()
	u, err := registerRequestToDomain(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, err := h.authService.Register(ctx, u)
	if err != nil {
		h.logger.Infof("error service registrate: %w", err)
		http.Error(w, `{"message": "internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(RegisterResponse{Token: token.Token})
}
