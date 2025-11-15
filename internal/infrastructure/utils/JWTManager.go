package utils

import (
	"context"
	"fmt"
	"log"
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

func (m *JWTManager) Validate(ctx context.Context, token string) (bool, error) {
	t, err := jwt.Parse(token, func(_ *jwt.Token) (any, error) { return m.accessSecret, nil })
	if err != nil {
		return false, fmt.Errorf("parse error: %w", err)
	}
	if !t.Valid {
		return false, fmt.Errorf("invalid token")
	}
	return true, nil
}

func (m *JWTManager) DecodeToken(ctx context.Context, token string) (entity.UserClaims, error) {
	t, err := jwt.Parse(token, func(_ *jwt.Token) (any, error) { return m.accessSecret, nil })
	if err != nil {
		return entity.UserClaims{}, fmt.Errorf("parse error: %w", err)
	}
	if !t.Valid {
		return entity.UserClaims{}, fmt.Errorf("invalid token")
	}

	userClaims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return entity.UserClaims{}, fmt.Errorf("invalid claims")
	}

	userMap, ok := userClaims["user"].(map[string]any)
	if !ok {
		log.Println("invalid user data in claims")
		return entity.UserClaims{}, fmt.Errorf("invalid claims")
	}

	username, ok := userMap["username"].(string)
	if !ok {
		log.Println("invalid user data in claims")
		return entity.UserClaims{}, fmt.Errorf("invalid claims")
	}
	id, ok := userMap["id"].(string)
	if !ok {
		log.Println("invalid user data in claims")
		return entity.UserClaims{}, fmt.Errorf("invalid claims")
	}
	u := entity.UserClaims{
		ID:       id,
		Username: username,
	}
	return u, nil

}
