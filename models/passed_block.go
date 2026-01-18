package _models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PassedBlock struct {
	ID        uuid.UUID  `json:"id"`
	UserID    int64      `json:"user_id"`
	BlockID   int64      `json:"block_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func (pb *PassedBlock) Scan(row pgx.Row) error {
	return row.Scan(
		&pb.ID,
		&pb.UserID,
		&pb.BlockID,
		&pb.CreatedAt,
		&pb.UpdatedAt,
		&pb.DeletedAt,
	)
}
