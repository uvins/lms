package image

import "github.com/google/uuid"

type Repository interface {
	CreateImage(image *Image) error
	GetImageByID(id uuid.UUID) (*Image, error)
	GetImageBySlug(slug string) (*Image, error)
}
