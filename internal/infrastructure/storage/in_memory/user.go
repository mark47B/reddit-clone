package inmemory

import (
	"context"
	"fmt"
	"sync"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type UserStore struct {
	Users map[entity.UserID]entity.User
	mu    sync.Mutex
}

func NewUserStore() *UserStore {
	return &UserStore{
		Users: make(map[entity.UserID]entity.User, 0),
	}
}

func (cu *UserStore) Store(ctx context.Context, u *entity.User) error {
	cu.mu.Lock()
	defer cu.mu.Unlock()

	if _, ok := cu.Users[u.ID]; ok {
		return fmt.Errorf("user with id %s already exist", u.ID)
	}
	cu.Users[u.ID] = *u
	return nil
}

func (cu *UserStore) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {

	cu.mu.Lock()
	defer cu.mu.Unlock()
	if len(cu.Users) == 0 {
		return nil, nil
	}
	u, ok := cu.Users[userID]
	if !ok {
		return nil, nil
	}
	return &u, nil
}
