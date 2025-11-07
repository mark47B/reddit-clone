package entity

type UserID = string

type User struct {
	ID       UserID `json:"user_id"`
	Password string `json:"password"`
	Username string `json:"username"`
}
