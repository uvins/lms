package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PassedTestPart struct {
	ID             uuid.UUID  `json:"id"`
	UserID         int64      `json:"user_id"`
	PartID         int64      `json:"part_id"`
	CorrectAnswers int32      `json:"correct_answers"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
}

func (ptp *PassedTestPart) Scan(row pgx.Row) error {
	return row.Scan(
		&ptp.ID,
		&ptp.UserID,
		&ptp.PartID,
		&ptp.CorrectAnswers,
		&ptp.CreatedAt,
		&ptp.UpdatedAt,
		&ptp.DeletedAt,
	)
}
