package inmemory

import (
	"context"
	"sync"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

type PostStore struct {
	mu    sync.RWMutex
	posts map[string]entity.Post
}

func NewPostStore() repository.PostRepository {
	return &PostStore{
		posts: make(map[string]entity.Post),
	}
}

func (s *PostStore) Save(ctx context.Context, post entity.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posts[post.ID] = post
	return nil
}

func (s *PostStore) FindAll(ctx context.Context) ([]entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	posts := make([]entity.Post, 0, len(s.posts))
	for _, post := range s.posts {
		posts = append(posts, post)
	}
	return posts, nil
}

func (s *PostStore) FindByID(ctx context.Context, id entity.PostID) (entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	post, exists := s.posts[id]
	if !exists {
		return entity.Post{}, repository.ErrPostNotFound
	}
	return post, nil
}

func (s *PostStore) FindByCategory(ctx context.Context, category string) ([]entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var posts []entity.Post
	for _, post := range s.posts {
		if string(post.Category) == category {
			posts = append(posts, post)
		}
	}
	return posts, nil
}

func (s *PostStore) FindByUser(ctx context.Context, userID entity.UserID) ([]entity.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var posts []entity.Post
	for _, post := range s.posts {
		if post.Author.ID == userID {
			posts = append(posts, post)
		}
	}
	return posts, nil
}

func (s *PostStore) Delete(ctx context.Context, id entity.PostID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.posts[id]; !exists {
		return repository.ErrPostNotFound
	}

	delete(s.posts, id)
	return nil
}
