package dto

import (
	"vedy/internal/models"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	Password     string `json:"password"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Organisation string `json:"organisation"`
	FirstName    string `json:"first_name"`
	MiddleName   string `json:"middle_name"`
	LastName     string `json:"last_name"`
}

type RegisterResponse struct {
	User    models.User `json:"user"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
}

type ProfileResponse struct {
	FirstName    string `json:"first_name"`
	MiddleName   string `json:"middle_name"`
	LastName     string `json:"last_name"`
	Organisation string `json:"organisation"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
}

type ChangePasswordRequest struct {
	UserId   uuid.UUID `json:"id"`
	Password string    `json:"password"`
}

type ChangePasswordResponse struct {
	User models.User `json:"user"`
}
