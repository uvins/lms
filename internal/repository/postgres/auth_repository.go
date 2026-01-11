package postgres

import (
	"context"
	"log"
	"vedy/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) AuthWithEmail(ctx context.Context, email, password string) (models.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, created_at, updated_at
        FROM users 
        WHERE email = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.Phone, &user.HashedPassword,
		&user.FirstName, &user.MiddleName, &user.LastName, &user.OrganisationName,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return models.User{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *AuthRepository) AuthWithPhone(ctx context.Context, phone string, password string) (models.User, error) {
	log.Println(phone)

	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, created_at, updated_at
        FROM users 
        WHERE phone = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, phone).Scan(
		&user.ID, &user.Email, &user.Phone, &user.HashedPassword,
		&user.FirstName, &user.MiddleName, &user.LastName, &user.OrganisationName,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		log.Println("Error is here!")
		return models.User{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}
