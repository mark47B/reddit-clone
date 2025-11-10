package repository

import (
	"context"
	"errors"

	e "github.com/mark47B/reddit-clone/internal/domain/entity"
)

var ErrUserNotFound = errors.New("user not found")
var ErrUserAlreadyExist = errors.New("user already exist")

type UserRepository interface {
	Store(ctx context.Context, u *e.User) error
	GetByID(ctx context.Context, id e.UserID) (*e.User, error)
	GetByUsername(ctx context.Context, username string) (*e.User, error)
	// Update() // ?
}
