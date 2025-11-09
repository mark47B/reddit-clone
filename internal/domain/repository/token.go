package repository

import (
	"context"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type TokenRepository interface {
	GenerateToken(ctx context.Context, u *entity.User) (string, error)
}
