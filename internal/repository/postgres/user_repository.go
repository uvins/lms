package postgres

import (
	"context"
	"log"
	"vedy/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Register(ctx context.Context, phone string, email string, hashedPassword string, organisation string, firstName string, middleName, lastName string) (models.User, error) {
	log.Println("Registration repository")

	query := `
        INSERT INTO users
            (email, phone, hashed_password, first_name, middle_name, last_name, organisation_name) 
        VALUES ($1, $2, $3, $4, $5, $6, $7) 
        RETURNING users.*`

	var user models.User
	err := r.db.QueryRow(ctx, query, email, phone, hashedPassword, firstName, middleName, lastName, organisation).Scan(
		&user.ID, &user.Email, &user.Phone, &user.HashedPassword, &user.FirstName, &user.MiddleName, &user.LastName, &user.OrganisationName, &user.Role, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, second_name, 
               organisation_name, created_at, updated_at
        FROM users 
        WHERE id = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.Phone, &user.HashedPassword,
		&user.FirstName, &user.MiddleName, &user.LastName, &user.OrganisationName,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, second_name, 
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

	return user, nil
}

func (r *AuthRepository) GetUserByPhone(ctx context.Context, phone string) (models.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, second_name, 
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
		return models.User{}, err
	}

	return user, nil
}

func (r *UserRepository) ViewProfile(ctx context.Context, userId uuid.UUID) (models.User, error) {
	const getUserQuery = `SELECT * FROM users WHERE id = $1`

	var user models.User
	err := r.db.QueryRow(ctx, getUserQuery, userId).Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.HashedPassword,
		&user.FirstName,
		&user.MiddleName,
		&user.LastName,
		&user.OrganisationName,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *UserRepository) Delete(ctx context.Context, userId uuid.UUID) error {
	const query = `DELETE * FROM users WHERE id=$1`

	_, err := r.db.Exec(ctx, query, userId)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) ChangePassword(ctx context.Context, hashedPassword string, userId uuid.UUID) (models.User, error) {
	const query = `UPDATE users SET hashed_password=$1 WHERE id=$2 RETURNING *`

	var user models.User
	err := r.db.QueryRow(ctx, query, hashedPassword, userId).Scan(&user)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}
