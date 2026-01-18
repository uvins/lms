package auth

import (
	"context"
	"time"
	"vedy/internal/domain/user"

	"github.com/google/uuid"
)

type AuthRepository interface {
	AuthWithEmail(ctx context.Context, email, password string) (user.User, error)
	AuthWithPhone(ctx context.Context, phone string, password string) (user.User, error)
}

type TokenRepository interface {
	CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresIn time.Duration) error
	ValidateRefreshToken(ctx context.Context, tokenHash string) (uuid.UUID, error)
	DeleteRefreshToken(ctx context.Context, tokenHash string) error
	DeleteAllUserTokens(ctx context.Context, userID uuid.UUID) error
}
