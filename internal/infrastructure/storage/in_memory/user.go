package inmemory

import (
	"context"
	"sync"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserStore struct {
	Users map[string]entity.User
	mu    sync.Mutex
}

func NewUserStore() *UserStore {
	return &UserStore{
		Users: make(map[string]entity.User, 0),
	}
}

func (cu *UserStore) Store(ctx context.Context, u *entity.User) error {
	cu.mu.Lock()
	defer cu.mu.Unlock()
	if _, ok := cu.Users[u.Username]; ok {
		return repository.ErrUserAlreadyExist
	}
	hashedPswd, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	cu.Users[u.Username] = entity.User{
		ID:       u.ID,
		Password: string(hashedPswd),
		Username: u.Username,
	}
	return nil
}

func (cu *UserStore) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {

	cu.mu.Lock()
	defer cu.mu.Unlock()
	if len(cu.Users) == 0 {
		return nil, repository.ErrUserNotFound
	}
	for _, currentUser := range cu.Users {
		if currentUser.ID == userID {
			return &currentUser, nil
		}
	}

	return nil, repository.ErrUserNotFound
}

func (cu *UserStore) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	cu.mu.Lock()
	defer cu.mu.Unlock()

	if len(cu.Users) == 0 {
		return nil, repository.ErrUserNotFound
	}
	u, ok := cu.Users[username]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return &u, nil
}
