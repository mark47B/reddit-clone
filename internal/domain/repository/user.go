package repository

import (
	e "github.com/mark47B/reddit-clone/internal/domain/entity"
)

type UserRepository interface {
	Get(id e.UserID) *e.User
}
