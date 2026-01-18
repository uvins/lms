package user

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Register(ctx context.Context, phone string, email string, hashedPassword string, organisation string, firstName string, middleName string, lastName string) (User, error)
	ViewProfile(ctx context.Context, userId uuid.UUID) (User, error)
}
