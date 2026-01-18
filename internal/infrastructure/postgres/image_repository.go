package postgres

import (
	"context"
	"vedy/internal/domain/image" // Изменен импорт

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageRepository struct {
	db *pgxpool.Pool
}

func NewImageRepository(db *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImage(img *image.Image) error {
	query := `
		INSERT INTO images (
			id, name, slug, url, path_to_file, 
			uploaded_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(context.Background(), query,
		img.ID,
		img.Name,
		img.Slug,
		img.URL,
		img.PathToFile,
		img.UploadedBy,
		img.CreatedAt,
		img.UpdatedAt,
	)

	return err
}

func (r *ImageRepository) GetImageByID(id uuid.UUID) (*image.Image, error) {
	query := `
		SELECT 
			id, name, slug, url, path_to_file, uploaded_by, 
			created_at, updated_at, deleted_at
		FROM images 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var img image.Image
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&img.ID,
		&img.Name,
		&img.Slug,
		&img.URL,
		&img.PathToFile,
		&img.UploadedBy,
		&img.CreatedAt,
		&img.UpdatedAt,
		&img.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &img, nil
}

func (r *ImageRepository) GetImageBySlug(slug string) (*image.Image, error) {
	query := `
		SELECT 
			id, name, slug, url, path_to_file, uploaded_by,
			created_at, updated_at, deleted_at
		FROM images 
		WHERE slug = $1 AND deleted_at IS NULL
	`

	var img image.Image
	err := r.db.QueryRow(context.Background(), query, slug).Scan(
		&img.ID,
		&img.Name,
		&img.Slug,
		&img.URL,
		&img.PathToFile,
		&img.UploadedBy,
		&img.CreatedAt,
		&img.UpdatedAt,
		&img.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &img, nil
}
