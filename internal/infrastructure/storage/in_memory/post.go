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
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	post.CalcUpvotePercentage()

	s.posts[post.ID] = post
	return nil
}

func (s *PostStore) FindAll(ctx context.Context) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	posts := make([]entity.Post, 0, len(s.posts))
	for _, post := range s.posts {
		postCopy := s.createPostCopy(post)
		posts = append(posts, postCopy)
	}
	return posts, nil
}

func (s *PostStore) FindByID(ctx context.Context, id string) (entity.Post, error) {
	select {
	case <-ctx.Done():
		return entity.Post{}, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	post, exists := s.posts[id]
	if !exists {
		return entity.Post{}, repository.ErrPostNotFound
	}

	return s.createPostCopy(post), nil
}

func (s *PostStore) FindByCategory(ctx context.Context, category string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var posts []entity.Post
	for _, post := range s.posts {
		if string(post.Category) == category {
			postCopy := s.createPostCopy(post)
			posts = append(posts, postCopy)
		}
	}
	return posts, nil
}

func (s *PostStore) FindByUserID(ctx context.Context, userID string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var posts []entity.Post
	for _, post := range s.posts {
		if post.Author.ID == userID {
			// Создаем копию поста для безопасного возврата
			postCopy := s.createPostCopy(post)
			posts = append(posts, postCopy)
		}
	}
	return posts, nil
}

func (s *PostStore) Delete(ctx context.Context, id string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.posts[id]; !exists {
		return repository.ErrPostNotFound
	}

	delete(s.posts, id)
	return nil
}

// createPostCopy создает глубокую копию поста для безопасного возврата из хранилища
func (s *PostStore) createPostCopy(post entity.Post) entity.Post {
	// Копируем базовые поля
	postCopy := entity.Post{
		ID:               post.ID,
		Title:            post.Title,
		URL:              post.URL,
		Author:           post.Author, // PostAuthor содержит только примитивы
		Category:         post.Category,
		Created:          post.Created,
		Views:            post.GetViews(), // Используем геттер для потокобезопасности
		Type:             post.Type,
		Text:             post.GetText(), // Используем геттер для потокобезопасности
		UpvotePercentage: post.CalcUpvotePercentage(),
	}

	// Копируем голоса через геттер
	votes := post.GetVotes()
	postCopy.Votes = make([]entity.PostVote, len(votes))
	copy(postCopy.Votes, votes)

	// Копируем комментарии через геттер
	comments := post.GetComments()
	postCopy.Comments = make([]entity.PostComment, len(comments))
	copy(postCopy.Comments, comments)

	return postCopy
}

func (s *PostStore) FindByUsername(ctx context.Context, username string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var posts []entity.Post
	for _, post := range s.posts {
		if post.Author.Username == username {
			// Создаем копию поста для безопасного возврата
			postCopy := s.createPostCopy(post)
			posts = append(posts, postCopy)
		}
	}

	if len(posts) == 0 {
		return nil, repository.ErrPostNotFound
	}

	return posts, nil
}
