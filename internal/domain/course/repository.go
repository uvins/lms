package course

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(
		ctx context.Context,
		name string,
		shortDescription string,
		fullDescription string,
		organisationName string,
		logoImageId uuid.UUID,
		authorId uuid.UUID,
	) (Course, error)
	GetCourseById(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (Course, error)
}
