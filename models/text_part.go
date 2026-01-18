package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TextPart struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Markdown    string     `json:"markdown"`
	PartID      int64      `json:"part_id"`
	IsPublished bool       `json:"is_published"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func (tp *TextPart) Scan(row pgx.Row) error {
	return row.Scan(
		&tp.ID,
		&tp.Name,
		&tp.Markdown,
		&tp.PartID,
		&tp.IsPublished,
		&tp.PublishedAt,
		&tp.CreatedAt,
		&tp.UpdatedAt,
		&tp.DeletedAt,
	)
}
