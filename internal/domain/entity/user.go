package entity

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserID = string

type User struct {
	ID       UserID `json:"user_id"`
	Password string `json:"password"`
	Username string `json:"username"`
}

func NewUser(pswd string, username string) *User {
	hashedPswd, _ := bcrypt.GenerateFromPassword([]byte(pswd), bcrypt.DefaultCost)
	// if err != nil {
	// 	return nil
	// }
	return &User{
		ID:       uuid.NewString(),
		Password: string(hashedPswd),
		Username: username,
	}
}
