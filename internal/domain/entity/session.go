package entity

import (
	"time"

	"github.com/google/uuid"
)

type SessionID = string

type Session struct {
	ID        SessionID  `json:"session_id"`
	UserID    string     `json:"user_id"`
	ExpiresAt time.Timer `json:"expires_at"`
}

func NewSession() Session {
	return Session{ID: uuid.New().String()}
}
