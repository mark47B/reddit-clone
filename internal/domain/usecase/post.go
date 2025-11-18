package usecase

import (
	"context"
	"fmt"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

// Create post
// Delet

type PostService struct {
	postRepo repository.PostRepository
}

func NewPostService(pr repository.PostRepository) PostService {
	return PostService{
		postRepo: pr,
	}
}

func (s *PostService) List(ctx context.Context) ([]entity.Post, error) {
	posts, err := s.postRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("error post repo - list: %w", err)
	}
	return posts, nil
}

func (s *PostService) GetByCategory(ctx context.Context, category entity.Category) ([]entity.Post, error) {

}

func (s *PostService) GetByUUID(ctx context.Context, category entity.Category) ([]entity.Post, error) {

}

func (s *PostService) CreatePost(ctx context.Context, p entity.Post) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	err := s.postRepo.Save(ctx, p)
	if err != nil {
		return fmt.Errorf("store err: %w", err)
	}
	return nil
}
