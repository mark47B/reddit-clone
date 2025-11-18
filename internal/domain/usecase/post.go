package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

type PostService struct {
	postRepo repository.PostRepository
}

func NewPostService(pr repository.PostRepository) PostService {
	return PostService{
		postRepo: pr,
	}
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

func (s *PostService) List(ctx context.Context) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	posts, err := s.postRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all posts err: %w", err)
	}
	return posts, nil
}

func (s *PostService) GetByID(ctx context.Context, id string) (entity.Post, error) {
	select {
	case <-ctx.Done():
		return entity.Post{}, ctx.Err()
	default:
	}

	post, err := s.postRepo.FindByID(ctx, id)
	if err != nil {
		return entity.Post{}, fmt.Errorf("find post by id err: %w", err)
	}
	return post, nil
}

func (s *PostService) GetByCategory(ctx context.Context, category string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	posts, err := s.postRepo.FindByCategory(ctx, category)
	if err != nil {
		return nil, fmt.Errorf("find posts by category err: %w", err)
	}
	return posts, nil
}

func (s *PostService) GetByUser(ctx context.Context, userID string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	posts, err := s.postRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find posts by user err: %w", err)
	}
	return posts, nil
}

func (s *PostService) DeletePost(ctx context.Context, id string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	err := s.postRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("delete post err: %w", err)
	}
	return nil
}

func (s *PostService) Upvote(ctx context.Context, postID, userID string) error {
	return s.updateVote(ctx, postID, userID, entity.VoteUp)
}

func (s *PostService) Downvote(ctx context.Context, postID, userID string) error {
	return s.updateVote(ctx, postID, userID, entity.VoteDown)
}

func (s *PostService) Unvote(ctx context.Context, postID, userID string) error {
	return s.updateVote(ctx, postID, userID, entity.VoteUn)
}

func (s *PostService) updateVote(ctx context.Context, postID, userID string, voteType entity.VoteType) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		return fmt.Errorf("find post for voting err: %w", err)
	}

	// Remove existing vote from this user
	newVotes := make([]entity.PostVote, 0, len(post.Votes))
	for _, vote := range post.Votes {
		if vote.UserID != userID {
			newVotes = append(newVotes, vote)
		}
	}

	// Add new vote if not unvote
	if voteType != entity.VoteUn {
		newVotes = append(newVotes, entity.PostVote{
			UserID: userID,
			Vote:   voteType.GetInt(),
		})
	}

	post.Votes = newVotes

	err = s.postRepo.Save(ctx, post)
	if err != nil {
		return fmt.Errorf("save post after vote err: %w", err)
	}

	return nil
}

func (s *PostService) IncrementViews(ctx context.Context, postID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		return fmt.Errorf("find post for increment views err: %w", err)
	}

	post.Views++

	err = s.postRepo.Save(ctx, post)
	if err != nil {
		return fmt.Errorf("save post after increment views err: %w", err)
	}

	return nil
}

// ----- comments -----

func (s *PostService) CreateComment(ctx context.Context, postID string, comment entity.PostComment) (*entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Проверяем существование поста
	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, repository.ErrPostNotFound
		}
		return nil, fmt.Errorf("error find post in repo: %w", err)
	}

	post.AddComment(comment)

	// Сохраняем обновленный пост в репозитории
	err = s.postRepo.Save(ctx, post)
	if err != nil {
		return nil, fmt.Errorf("error save to repo: %w", err)
	}

	return &post, nil
}

func (s *PostService) DeleteComment(ctx context.Context, postID, commentID, userID string) (*entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Проверяем существование поста
	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, repository.ErrPostNotFound
		}
		return nil, fmt.Errorf("error find post in repo: %w", err)
	}

	// Получаем комментарий для проверки авторства
	comment, err := post.GetCommentByID(commentID)
	if err != nil {
		return nil, entity.ErrCommentNotFound
	}

	// Проверяем права доступа (только автор комментария может удалить)
	if comment.Author.ID != userID {
		return nil, entity.ErrForbidden
	}

	// Удаляем комментарий через потокобезопасный метод
	err = post.DeleteComment(commentID)
	if err != nil {
		return nil, fmt.Errorf("error deleting comment: %w", err)
	}

	// Сохраняем обновленный пост в репозитории
	err = s.postRepo.Save(ctx, post)
	if err != nil {
		return nil, fmt.Errorf("error save to repo: %w", err)
	}

	return &post, nil
}

func (s *PostService) GetByUsername(ctx context.Context, username string) ([]entity.Post, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	posts, err := s.postRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("find posts by username err: %w", err)
	}
	return posts, nil
}
