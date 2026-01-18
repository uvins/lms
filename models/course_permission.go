package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CoursePermission struct {
	ID             uuid.UUID  `json:"id"`
	UserID         int64      `json:"user_id"`
	CourseID       int64      `json:"course_id"`
	PermissionType string     `json:"permission_type"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
}

func (cp *CoursePermission) Scan(row pgx.Row) error {
	return row.Scan(
		&cp.ID,
		&cp.UserID,
		&cp.CourseID,
		&cp.CreatedAt,
		&cp.UpdatedAt,
		&cp.DeletedAt,
	)
}
