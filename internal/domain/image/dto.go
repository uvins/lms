package image

import (
	"time"

	"github.com/google/uuid"
)

type ImageResponse struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	URL        string     `json:"url"`
	PathToFile string     `json:"path_to_file"`
	UploadedBy *uuid.UUID `json:"uploaded_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type UploadImageResponse struct {
	Message string        `json:"message"`
	Image   ImageResponse `json:"image"`
	Path    string        `json:"path"`
}
