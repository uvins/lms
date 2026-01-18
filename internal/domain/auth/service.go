package auth

import (
	"context"
	"time"
	"vedy/config"
	"vedy/internal/shared/utils"

	"github.com/google/uuid"
)

type AuthService struct {
	authRepo  AuthRepository
	tokenRepo TokenRepository
	config    config.Config
}

func NewAuthService(authRepo AuthRepository, tokenRepo TokenRepository, config config.Config) *AuthService {
	return &AuthService{
		authRepo:  authRepo,
		tokenRepo: tokenRepo,
		config:    config,
	}
}

func (s *AuthService) AuthWithEmail(ctx context.Context, email, password string) (AuthResponse, error) {
	user, err := s.authRepo.AuthWithEmail(ctx, email, password)
	if err != nil {
		return AuthResponse{}, err
	}

	return s.generateTokens(ctx, user.ID)
}

func (s *AuthService) AuthWithPhone(ctx context.Context, phone, password string) (AuthResponse, error) {
	user, err := s.authRepo.AuthWithPhone(ctx, phone, password)
	if err != nil {
		return AuthResponse{}, err
	}

	return s.generateTokens(ctx, user.ID)
}

func (s *AuthService) generateTokens(ctx context.Context, userID uuid.UUID) (AuthResponse, error) {
	// 1. Access Token (15 минут)
	accessToken, err := utils.GenerateAccessToken(userID.String(), s.config)
	if err != nil {
		return AuthResponse{}, err
	}

	// 2. Refresh Token (30 дней)
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return AuthResponse{}, err
	}
	tokenHash := utils.HashToken(refreshToken)

	err = s.tokenRepo.CreateRefreshToken(ctx, userID, tokenHash, 30*24*time.Hour)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    15 * 60,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (AuthResponse, error) {
	tokenHash := utils.HashToken(refreshToken)

	userID, err := s.tokenRepo.ValidateRefreshToken(ctx, tokenHash)
	if err != nil {
		return AuthResponse{}, err
	}

	err = s.tokenRepo.DeleteRefreshToken(ctx, tokenHash)
	if err != nil {
		return AuthResponse{}, err
	}

	return s.generateTokens(ctx, userID)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := utils.HashToken(refreshToken)
	return s.tokenRepo.DeleteRefreshToken(ctx, tokenHash)
}

func (s *AuthService) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	userIDStr, err := utils.ValidateAccessToken(tokenString, s.config)
	if err != nil {
		return uuid.Nil, err
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, err
	}

	return userID, nil
}
