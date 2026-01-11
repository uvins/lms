package service

import (
	"context"
	"fmt"
	"vedy/internal/models"

	"github.com/google/uuid"
)

type CourseRepository interface {
	Create(
		ctx context.Context,
		name string,
		shortDescription string,
		fullDescription string,
		organisationName string,
		logoImageId uuid.UUID,
		authorId uuid.UUID,
	) (models.Course, error)
	GetCourseById(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (models.Course, error)
}

type CourseService struct {
	repository CourseRepository
}

func NewCourseService(repository CourseRepository) *CourseService {
	return &CourseService{
		repository: repository,
	}
}

func (s *CourseService) Create(
	ctx context.Context,
	name string,
	shortDescription string,
	fullDescription string,
	organisation string,
	logoImageId uuid.UUID,
	userId uuid.UUID) (models.Course, error) {

	err := validateCreateValues(name, shortDescription, fullDescription, organisation, logoImageId, userId)
	if err != nil {
		return models.Course{}, err
	}

	course, err := s.repository.Create(ctx, name, shortDescription, fullDescription, organisation, logoImageId, userId)
	if err != nil {
		return models.Course{}, err
	}

	return course, nil
}

func (s *CourseService) GetCourseForUser(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (models.Course, error) {
	course, err := s.repository.GetCourseById(ctx, userId, courseId)
	if err != nil {
		return models.Course{}, err
	}

	return course, nil
}

func validateCreateValues(
	name string,
	shortDescription string,
	fullDescription string,
	organisation string,
	logoImageId uuid.UUID,
	userId uuid.UUID) error {
	if len(name) <= 4 {
		return fmt.Errorf("Name length should be more than 6")
	}
	if len(shortDescription) <= 4 {
		return fmt.Errorf("Short description length should be more than 4")
	}
	if len(fullDescription) <= 4 {
		return fmt.Errorf("Full description length should be more than 4")
	}
	if len(organisation) == 0 {
		return fmt.Errorf("Organisation name is required")
	}
	if logoImageId == uuid.Nil {
		return fmt.Errorf("Logo image is required")
	}
	if userId == uuid.Nil {
		return fmt.Errorf("Author is required")
	}

	return nil
}
