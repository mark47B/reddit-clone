package repository

import (
	"context"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type TokenRepository interface {
	Validate(ctx context.Context, token string) (bool, error)
	DecodeToken(ctx context.Context, token string) (entity.UserClaims, error)
	GenerateToken(ctx context.Context, u *entity.User) (string, error)
}
