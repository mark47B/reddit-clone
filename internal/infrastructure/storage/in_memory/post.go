package inmemory

import (
	"context"
	"sync"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

type PostStore struct {
	mu    sync.RWMutex
	posts map[entity.PostID]entity.Post
}

func NewPostStore() repository.PostRepository {
	return &PostStore{
		posts: make(map[entity.PostID]entity.Post),
	}
}

func (s *PostStore) List(ctx context.Context) ([]entity.Post, error) {
	newPosts := []entity.Post{}
	s.mu.RLock()
	defer s.mu.RLocker().Unlock()

	for _, p := range s.posts {
		newPosts = append(newPosts, p)
	}
	return newPosts, nil
}

func (s *PostStore) GetByID(ctx context.Context, postID entity.PostID) (entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RLocker().Unlock()
	return entity.Post{}, nil
}

func (s *PostStore) GetByUserID(ctx context.Context, userID entity.UserID) ([]entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RLocker().Unlock()
	return []entity.Post{}, nil
}

func (s *PostStore) Save(ctx context.Context, post entity.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posts[post.ID] = post
	return nil
}
