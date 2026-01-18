package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Block struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CourseID    int64      `json:"course_id"`
	IsPublished bool       `json:"is_published"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func (b *Block) Scan(row pgx.Row) error {
	return row.Scan(
		&b.ID,
		&b.Name,
		&b.Description,
		&b.CourseID,
		&b.IsPublished,
		&b.CreatedAt,
		&b.PublishedAt,
		&b.UpdatedAt,
		&b.DeletedAt,
	)
}
