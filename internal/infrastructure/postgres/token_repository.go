package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TokenRepository struct {
	db *pgxpool.Pool
}

func NewTokenRepository(db *pgxpool.Pool) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresIn time.Duration) error {
	expiresAt := time.Now().Add(expiresIn)

	query := `
        INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
        VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query, userID, tokenHash, expiresAt)
	return err
}

func (r *TokenRepository) ValidateRefreshToken(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	query := `
        SELECT user_id 
        FROM refresh_tokens 
        WHERE token_hash = $1 
          AND expires_at > NOW()`

	var userID uuid.UUID
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, errors.New("invalid or expired refresh token")
	}

	return userID, err
}

func (r *TokenRepository) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM refresh_tokens WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

func (r *TokenRepository) DeleteAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}
