package repository

import (
	"context"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type PostRepository interface {
	Save(ctx context.Context, post entity.Post) error
	GetByID(ctx context.Context, postID entity.PostID) (entity.Post, error)
	GetByUserID(ctx context.Context, userID entity.UserID) ([]entity.Post, error)
	List(ctx context.Context) ([]entity.Post, error)
	// Update
	// Delete
}
