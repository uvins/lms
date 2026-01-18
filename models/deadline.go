package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Deadline struct {
	ID           uuid.UUID  `json:"id"`
	UserID       int64      `json:"user_id"`
	CourseID     int64      `json:"course_id"`
	BlockID      int64      `json:"block_id"`
	DeadlineTime time.Time  `json:"deadline_time"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

func (d *Deadline) Scan(row pgx.Row) error {
	return row.Scan(
		&d.ID,
		&d.UserID,
		&d.CourseID,
		&d.BlockID,
		&d.DeadlineTime,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.DeletedAt,
	)
}
