package postgres

import (
	"context"
	"log"
	"vedy/internal/domain/user" // Изменен импорт

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Register(ctx context.Context, phone string, email string, hashedPassword string, organisation string, firstName string, middleName, lastName string) (user.User, error) {
	log.Println("Registration repository")

	query := `
        INSERT INTO users
            (email, phone, hashed_password, first_name, middle_name, last_name, organisation_name) 
        VALUES ($1, $2, $3, $4, $5, $6, $7) 
        RETURNING id, email, phone, hashed_password, first_name, middle_name, last_name, organisation_name, role, created_at, updated_at, deleted_at`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, query, email, phone, hashedPassword, firstName, middleName, lastName, organisation).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword, &u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName, &u.Role, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, role, created_at, updated_at, deleted_at
        FROM users 
        WHERE id = $1 AND deleted_at IS NULL`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName, &u.Role,
		&u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (user.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, role, created_at, updated_at, deleted_at
        FROM users 
        WHERE email = $1 AND deleted_at IS NULL`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName, &u.Role,
		&u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) GetUserByPhone(ctx context.Context, phone string) (user.User, error) {
	query := `
        SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
               organisation_name, role, created_at, updated_at, deleted_at
        FROM users 
        WHERE phone = $1 AND deleted_at IS NULL`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, query, phone).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName, &u.Role,
		&u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) ViewProfile(ctx context.Context, userId uuid.UUID) (user.User, error) {
	const getUserQuery = `
		SELECT id, email, phone, hashed_password, first_name, middle_name, last_name, 
		       organisation_name, role, created_at, updated_at, deleted_at 
		FROM users 
		WHERE id = $1 AND deleted_at IS NULL`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, getUserQuery, userId).Scan(
		&u.ID,
		&u.Email,
		&u.Phone,
		&u.HashedPassword,
		&u.FirstName,
		&u.MiddleName,
		&u.LastName,
		&u.OrganisationName,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) Delete(ctx context.Context, userId uuid.UUID) error {
	const query = `UPDATE users SET deleted_at = NOW() WHERE id=$1 AND deleted_at IS NULL`

	_, err := r.db.Exec(ctx, query, userId)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) ChangePassword(ctx context.Context, hashedPassword string, userId uuid.UUID) (user.User, error) {
	const query = `
		UPDATE users 
		SET hashed_password=$1, updated_at=NOW() 
		WHERE id=$2 AND deleted_at IS NULL 
		RETURNING id, email, phone, hashed_password, first_name, middle_name, last_name, 
		          organisation_name, role, created_at, updated_at, deleted_at`

	var u user.User // Переименовано
	err := r.db.QueryRow(ctx, query, hashedPassword, userId).Scan(
		&u.ID, &u.Email, &u.Phone, &u.HashedPassword,
		&u.FirstName, &u.MiddleName, &u.LastName, &u.OrganisationName, &u.Role,
		&u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}
