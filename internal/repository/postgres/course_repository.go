package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"vedy/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CourseRepository struct {
	db *pgxpool.Pool
}

func NewCourseRepository(db *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{
		db: db,
	}
}

func (r *CourseRepository) Create(
	ctx context.Context,
	name string,
	shortDescription string,
	fullDescription string,
	organisationName string,
	logoImageId uuid.UUID,
	authorId uuid.UUID,
) (models.Course, error) {
	const createCourseQuery = `INSERT INTO courses (name, short_description, full_description,
                     organisation_name, logo_image_id, author_id, is_published) 
	VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *`

	var course models.Course

	err := r.db.QueryRow(ctx, createCourseQuery, name, shortDescription, fullDescription, organisationName,
		logoImageId, authorId, false).Scan(
		&course.ID,
		&course.Name,
		&course.ShortDescription,
		&course.FullDescription,
		&course.OrganisationName,
		&course.LogoImageID,
		&course.AuthorID,
		&course.IsPublished,
		&course.CreatedAt,
		&course.PublishedAt,
		&course.UpdatedAt,
		&course.DeletedAt,
	)
	if err != nil {
		log.Println("Error creating course:", err)
		return course, err
	}

	return course, nil
}

func (r *CourseRepository) GetCourseById(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (models.Course, error) {
	const getCourseOfUserByIdQuery = `
    SELECT 
        c.*,
        (c.author_id=$1 
         OR EXISTS(SELECT 1 FROM course_permissions WHERE user_id=$1 AND course_id=$2)
		 OR EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin')
        ) as has_access
    FROM courses c 
    WHERE c.id=$2`

	var course models.Course
	var hasAccess bool

	err := r.db.QueryRow(ctx, getCourseOfUserByIdQuery, userId, courseId).Scan(
		&course.ID,
		&course.Name,
		&course.ShortDescription,
		&course.FullDescription,
		&course.OrganisationName,
		&course.LogoImageID,
		&course.AuthorID,
		&course.IsPublished,
		&course.CreatedAt,
		&course.PublishedAt,
		&course.UpdatedAt,
		&course.DeletedAt,
		&hasAccess,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Course{}, fmt.Errorf("Course not found")
		}
		return models.Course{}, fmt.Errorf("Database error: %w", err)
	}

	if !hasAccess {
		return models.Course{}, fmt.Errorf("You don't have permission to view this content")
	}

	return course, nil
}

func (r *CourseRepository) GetCoursesForUser(ctx context.Context, userId uuid.UUID) ([]models.Course, error) {
	const getCoursesForUserQuery = `SELECT c.*, (c.author_id=$1 OR EXISTS(SELECT 1 FROM course_permissions WHERE user_id=$1 AND course_id=c.id)) FROM courses c`

	var courses []models.Course

	rows, err := r.db.Query(ctx, getCoursesForUserQuery, userId)
	if err != nil {
		return courses, fmt.Errorf("Database error: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var course models.Course
		var hasAccess bool

		err = rows.Scan(
			&course.ID,
			&course.Name,
			&course.ShortDescription,
			&course.FullDescription,
			&course.OrganisationName,
			&course.LogoImageID,
			&course.AuthorID,
			&course.IsPublished,
			&course.CreatedAt,
			&course.PublishedAt,
			&course.UpdatedAt,
			&hasAccess)
		if err != nil {
			return courses, fmt.Errorf("Database error: %w", err)
		}

		if !hasAccess {
			continue
		}
		courses = append(courses, course)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return courses, nil
}

func (r *CourseRepository) GetCoursesForAdmin(ctx context.Context, userId uuid.UUID) ([]models.Course, error) {
	const getCoursesForAdminQuery = `SELECT c.*, EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin') FROM courses c`

	var courses []models.Course

	rows, err := r.db.Query(ctx, getCoursesForAdminQuery, userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return courses, nil
		}
		return courses, fmt.Errorf("Database error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var course models.Course
		var hasAccess bool

		err = rows.Scan(
			&course.ID,
			&course.Name,
			&course.ShortDescription,
			&course.FullDescription,
			&course.OrganisationName,
			&course.LogoImageID,
			&course.AuthorID,
			&course.IsPublished,
			&course.CreatedAt,
			&course.PublishedAt,
			&course.UpdatedAt,
			&hasAccess)

		if err != nil {
			return courses, fmt.Errorf("Database error: %w", err)
		}
		if !hasAccess {
			return courses, fmt.Errorf("You don't have permission to view this content")
		}

		courses = append(courses, course)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return courses, nil
}

func (r *CourseRepository) GivePermission(ctx context.Context, authorId uuid.UUID, userId uuid.UUID, courseId uuid.UUID, permissionType string) error {
	const checkIsUserIsAuthor = `SELECT EXISTS(SELECT 1 FROM courses WHERE author_id=$1 AND course_id=$2)`
	const givePermissionToCourse = `INSERT INTO course_permissions (user_id, course_id, permission_type) VALUES ($1, $2, $3)`

	var isAuthor bool

	err := r.db.QueryRow(ctx, checkIsUserIsAuthor, userId, courseId).Scan(&isAuthor)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("You can't give permission someone to this course")
		}
	}
	if !isAuthor {
		return errors.New("You can't give permission someone to this course")
	}

	_, err = r.db.Exec(ctx, givePermissionToCourse, userId, courseId, permissionType)
	if err != nil {
		return err
	}

	return nil
}
