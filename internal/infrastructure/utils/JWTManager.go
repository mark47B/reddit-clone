package utils

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mark47B/reddit-clone/internal/configs"
	"github.com/mark47B/reddit-clone/internal/domain/entity"
)

type JWTManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

func NewJWTManager(cfg configs.AuthConfig) *JWTManager {
	return &JWTManager{
		accessSecret:  []byte(cfg.JWTSecretKey),
		refreshSecret: []byte(cfg.JWTRefreshSecret),
		accessTTL:     cfg.JWTAccessTTL,
		refreshTTL:    cfg.JWTRefreshTTL,
	}
}

func (m *JWTManager) GenerateToken(ctx context.Context, u *entity.User) (string, error) {
	c := jwt.MapClaims{
		"user": map[string]string{
			"id":       u.ID,
			"username": u.Username,
		},
		"exp": time.Now().Add(m.refreshTTL).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return t.SignedString(m.accessSecret)
}
