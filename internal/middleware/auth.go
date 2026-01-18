package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"vedy/internal/shared/utils"

	"github.com/google/uuid"
)

type authService interface {
	ValidateAccessToken(tokenString string) (uuid.UUID, error)
}

func AuthMiddleware(authService authService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.Response(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				utils.Response(w, http.StatusUnauthorized, "Token is not in Bearer format")
				return
			}

			accessToken := parts[1]

			userID, err := authService.ValidateAccessToken(accessToken)
			if err != nil {
				utils.Response(w, http.StatusUnauthorized, "Token is not valid")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("user not found")
	}
	return userID, nil
}

type contextKey string

const (
	UserIDKey contextKey = "user_id"
)
