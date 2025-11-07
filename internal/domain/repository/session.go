package repository

import (
	"context"

	e "github.com/mark47B/reddit-clone/internal/domain/entity"
)

type SessionRepository interface {
	Add(ctx context.Context, id e.SessionID) (e.SessionID, error)
	Get(ctx context.Context, id e.SessionID) *e.Session
	Delete(ctx context.Context, id e.SessionID) (bool, error)
}
