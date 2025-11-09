package usecase

import (
	"context"
	"fmt"
	"log"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

type AuthService struct {
	tr repository.TokenRepository
	ur repository.UserRepository
}

func NewAuthService(tokenRepo repository.TokenRepository, userRepo repository.UserRepository) *AuthService {
	return &AuthService{tr: tokenRepo, ur: userRepo}
}

func (s *AuthService) Login() {

}

func (s *AuthService) Register(ctx context.Context, u *entity.User) (*entity.JWTToken, error) {
	// check existance
	existanceUser, err := s.ur.GetByID(ctx, u.ID)
	if err != nil {
		log.Println("error get user by ID")
		return nil, fmt.Errorf("error get user by ID: %w", err)
	}
	if existanceUser != nil {
		return nil, fmt.Errorf("user with username %s exist", u.Username)
	}

	// save user
	if err := s.ur.Store(ctx, u); err != nil {
		log.Println("error create user")
		return nil, fmt.Errorf("error create user: %w", err)
	}

	// generate token
	token, err := s.tr.GenerateToken(ctx, u)
	if err != nil {
		log.Printf("error generate token: %s", err.Error())
		return nil, fmt.Errorf("error generate token: %w", err)
	}
	return &entity.JWTToken{Token: token}, nil
}

func (s *AuthService) Refresh() {

}

func (s *AuthService) Logout() {

}
