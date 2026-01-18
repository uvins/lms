package _models

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	ShortDescription string     `json:"short_description"`
	FullDescription  string     `json:"full_description"`
	OrganisationName string     `json:"organisation_name"`
	LogoImageID      uuid.UUID  `json:"logo_image_id"`
	AuthorID         uuid.UUID  `json:"author_id"`
	IsPublished      bool       `json:"is_published"`
	CreatedAt        time.Time  `json:"created_at"`
	PublishedAt      *time.Time `json:"published_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`
}
