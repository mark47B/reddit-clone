package entity

import (
	"github.com/google/uuid"
)

type UserID = string

type User struct {
	ID       UserID `json:"user_id"`
	Password string `json:"password"`
	Username string `json:"username"`
}

func NewUser(pswd string, username string) (*User, error) {
	return &User{
		ID:       uuid.NewString(),
		Password: pswd,
		Username: username,
	}, nil
}
