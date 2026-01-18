package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Answer struct {
	ID        uuid.UUID  `json:"id"`
	Name      *string    `json:"name"`
	IsCorrect bool       `json:"is_correct"`
	TestID    int64      `json:"test_id"`
	ImageID   *int64     `json:"image_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func (a *Answer) Scan(row pgx.Row) error {
	return row.Scan(
		&a.ID,
		&a.Name,
		&a.IsCorrect,
		&a.TestID,
		&a.ImageID,
		&a.CreatedAt,
		&a.UpdatedAt,
		&a.DeletedAt,
	)
}
