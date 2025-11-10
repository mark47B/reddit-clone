package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	tr repository.TokenRepository
	ur repository.UserRepository
}

func NewAuthService(tokenRepo repository.TokenRepository, userRepo repository.UserRepository) *AuthService {
	return &AuthService{tr: tokenRepo, ur: userRepo}
}

func (s *AuthService) Login(ctx context.Context, u *entity.User) (*entity.JWTToken, error) {
	// get user
	fmt.Println("1")

	user, err := s.ur.GetByUsername(ctx, u.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("error while getting user by id: %w", err)
	}

	// validate password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(u.Password)); err != nil {
		return nil, fmt.Errorf("error comparison hash and plain pswds: %w", err)
	}
	fmt.Println("3")
	// generate JWT
	var token entity.JWTToken
	token.Token, err = s.tr.GenerateToken(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("error generate token: %w", err)
	}
	return &token, nil
}

func (s *AuthService) Register(ctx context.Context, u *entity.User) (*entity.JWTToken, error) {
	// check existance
	existanceUser, err := s.ur.GetByUsername(ctx, u.Username)
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, fmt.Errorf("error get user by username: %w", err)
	}
	if existanceUser != nil {
		return nil, repository.ErrUserAlreadyExist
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
