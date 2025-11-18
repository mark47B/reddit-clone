package repository

import (
	"context"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type PostRepository interface {
	Save(ctx context.Context, post entity.Post) error
	GetByUserID(ctx context.Context, userID entity.UserID) ([]entity.Post, error)
	List(ctx context.Context) ([]entity.Post, error)
	FindByID(ctx context.Context, id string) (entity.Post, error)
	FindByCategory(ctx context.Context, category string) ([]entity.Post, error)
	FindByUser(ctx context.Context, userID string) ([]entity.Post, error)
	Delete(ctx context.Context, id string) error
}
