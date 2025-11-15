package middlewares

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/mark47B/reddit-clone/internal/domain/entity"
	"github.com/mark47B/reddit-clone/internal/domain/repository"
)

var userCtxKey = "user_claims"

func AuthMiddleware(auth repository.TokenRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			token := r.Header.Get("Authorization")
			if !strings.HasPrefix(token, "Bearer ") {
				http.Error(w, `{"message": "invalid token"}`, http.StatusUnauthorized)
				return
			}
			token = strings.TrimPrefix(token, "Bearer ")

			isAccepted, err := auth.Validate(ctx, token)
			if err != nil {
				http.Error(w, `{"message": "invalid token"}`, http.StatusUnauthorized)
				return
			}
			if !isAccepted {
				http.Error(w, `{"message": "invalid token"}`, http.StatusUnauthorized)
				return
			}

			user, err := auth.DecodeToken(ctx, token)
			if err != nil {
				log.Printf("decode token error: %w", err)
				http.Error(w, `{"message": "invalid token"}`, http.StatusUnauthorized)
				return
			}
			ctx = context.WithValue(r.Context(), userCtxKey, user)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}

func GetUser(ctx context.Context) (entity.UserClaims, bool) {
	user, ok := ctx.Value(userCtxKey).(entity.UserClaims)
	return user, ok
}
