package repository

import (
	"context"
	"errors"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

var ErrPostNotFound = errors.New("post not found")

type PostRepository interface {
	Save(ctx context.Context, post entity.Post) error
	FindAll(ctx context.Context) ([]entity.Post, error)
	FindByID(ctx context.Context, id entity.PostID) (entity.Post, error)
	FindByCategory(ctx context.Context, category string) ([]entity.Post, error)
	FindByUserID(ctx context.Context, userID entity.UserID) ([]entity.Post, error)
	FindByUsername(ctx context.Context, username string) ([]entity.Post, error)

	Delete(ctx context.Context, id entity.PostID) error
}
