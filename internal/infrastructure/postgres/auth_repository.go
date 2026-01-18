package postgres

import (
	"context"
	"log"
	"vedy/internal/domain/user" // Изменен импорт с _models на user

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) AuthWithEmail(ctx context.Context, email, password string) (user.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, created_at, updated_at
        FROM users 
        WHERE email = $1`

	var u user.User // Переименовано с user на u
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.HashedPassword), []byte(password))
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *AuthRepository) AuthWithPhone(ctx context.Context, phone string, password string) (user.User, error) {
	log.Println(phone)

	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, created_at, updated_at
        FROM users 
        WHERE phone = $1`

	var u user.User // Переименовано с user на u
	err := r.db.QueryRow(ctx, query, phone).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		log.Println("Error is here!")
		return user.User{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.HashedPassword), []byte(password))
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}
