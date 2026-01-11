package postgres

import (
	"context"
	"vedy/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageRepository struct {
	db *pgxpool.Pool
}

func NewImageRepository(db *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImage(image *models.Image) error {
	query := `
		INSERT INTO images (
			id, name, slug, url, path_to_file, 
			uploaded_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(context.Background(), query,
		image.ID,
		image.Name,
		image.Slug,
		image.URL,
		image.PathToFile,
		image.UploadedBy,
		image.CreatedAt,
		image.UpdatedAt,
	)

	return err
}

func (r *ImageRepository) GetImageByID(id uuid.UUID) (*models.Image, error) {
	query := `
		SELECT 
			id, name, slug, url, path_to_file, uploaded_by, 
			created_at, updated_at, deleted_at
		FROM images 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var image models.Image
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&image.ID,
		&image.Name,
		&image.Slug,
		&image.URL,
		&image.PathToFile,
		&image.UploadedBy,
		&image.CreatedAt,
		&image.UpdatedAt,
		&image.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &image, nil
}

func (r *ImageRepository) GetImageBySlug(slug string) (*models.Image, error) {
	query := `
		SELECT 
			id, name, slug, url, path_to_file, uploaded_by,
			created_at, updated_at, deleted_at
		FROM images 
		WHERE slug = $1 AND deleted_at IS NULL
	`

	var image models.Image
	err := r.db.QueryRow(context.Background(), query, slug).Scan(
		&image.ID,
		&image.Name,
		&image.Slug,
		&image.URL,
		&image.PathToFile,
		&image.UploadedBy,
		&image.CreatedAt,
		&image.UpdatedAt,
		&image.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &image, nil
}
