package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"vedy/internal/domain/course"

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
) (course.Course, error) {
	const createCourseQuery = `INSERT INTO courses (name, short_description, full_description,
                     organisation_name, logo_image_id, author_id, is_published) 
	VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *`

	var c course.Course // Переименовали переменную, чтобы избежать конфликта с именем пакета

	err := r.db.QueryRow(ctx, createCourseQuery, name, shortDescription, fullDescription, organisationName,
		logoImageId, authorId, false).Scan(
		&c.ID,
		&c.Name,
		&c.ShortDescription,
		&c.FullDescription,
		&c.OrganisationName,
		&c.LogoImageID,
		&c.AuthorID,
		&c.IsPublished,
		&c.CreatedAt,
		&c.PublishedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		log.Println("Error creating course:", err)
		return course.Course{}, err // Возвращаем пустую структуру, а не переменную с ошибкой
	}

	return c, nil
}

func (r *CourseRepository) GetCourseById(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (course.Course, error) {
	const getCourseOfUserByIdQuery = `
    SELECT 
        c.*,
        (c.author_id=$1 
         OR EXISTS(SELECT 1 FROM course_permissions WHERE user_id=$1 AND course_id=$2)
		 OR EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin')
        ) as has_access
    FROM courses c 
    WHERE c.id=$2`

	var c course.Course
	var hasAccess bool

	err := r.db.QueryRow(ctx, getCourseOfUserByIdQuery, userId, courseId).Scan(
		&c.ID,
		&c.Name,
		&c.ShortDescription,
		&c.FullDescription,
		&c.OrganisationName,
		&c.LogoImageID,
		&c.AuthorID,
		&c.IsPublished,
		&c.CreatedAt,
		&c.PublishedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
		&hasAccess,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return course.Course{}, fmt.Errorf("course not found")
		}
		return course.Course{}, fmt.Errorf("database error: %w", err)
	}

	if !hasAccess {
		return course.Course{}, fmt.Errorf("you don't have permission to view this content")
	}

	return c, nil
}

func (r *CourseRepository) GetCoursesForUser(ctx context.Context, userId uuid.UUID) ([]course.Course, error) {
	const getCoursesForUserQuery = `SELECT c.*, (c.author_id=$1 OR EXISTS(SELECT 1 FROM course_permissions WHERE user_id=$1 AND course_id=c.id)) FROM courses c`

	var courses []course.Course

	rows, err := r.db.Query(ctx, getCoursesForUserQuery, userId)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var c course.Course
		var hasAccess bool

		err = rows.Scan(
			&c.ID,
			&c.Name,
			&c.ShortDescription,
			&c.FullDescription,
			&c.OrganisationName,
			&c.LogoImageID,
			&c.AuthorID,
			&c.IsPublished,
			&c.CreatedAt,
			&c.PublishedAt,
			&c.UpdatedAt,
			&c.DeletedAt,
			&hasAccess)
		if err != nil {
			return nil, fmt.Errorf("database error: %w", err)
		}

		if !hasAccess {
			continue
		}
		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return courses, nil
}

func (r *CourseRepository) GetCoursesForAdmin(ctx context.Context, userId uuid.UUID) ([]course.Course, error) {
	const getCoursesForAdminQuery = `SELECT c.*, EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin') as is_admin FROM courses c`

	var courses []course.Course

	rows, err := r.db.Query(ctx, getCoursesForAdminQuery, userId)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var c course.Course
		var isAdmin bool

		err = rows.Scan(
			&c.ID,
			&c.Name,
			&c.ShortDescription,
			&c.FullDescription,
			&c.OrganisationName,
			&c.LogoImageID,
			&c.AuthorID,
			&c.IsPublished,
			&c.CreatedAt,
			&c.PublishedAt,
			&c.UpdatedAt,
			&c.DeletedAt,
			&isAdmin)

		if err != nil {
			return nil, fmt.Errorf("database error: %w", err)
		}

		if !isAdmin {
			return nil, fmt.Errorf("you don't have permission to view this content")
		}

		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return courses, nil
}

func (r *CourseRepository) GivePermission(ctx context.Context, authorId uuid.UUID, userId uuid.UUID, courseId uuid.UUID, permissionType string) error {
	const checkIsUserIsAuthor = `SELECT EXISTS(SELECT 1 FROM courses WHERE author_id=$1 AND id=$2) as is_author`
	const givePermissionToCourse = `INSERT INTO course_permissions (user_id, course_id, permission_type) VALUES ($1, $2, $3)`

	var isAuthor bool

	err := r.db.QueryRow(ctx, checkIsUserIsAuthor, authorId, courseId).Scan(&isAuthor)
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	if !isAuthor {
		return fmt.Errorf("you can't give permission to this course")
	}

	_, err = r.db.Exec(ctx, givePermissionToCourse, userId, courseId, permissionType)
	if err != nil {
		return fmt.Errorf("failed to give permission: %w", err)
	}

	return nil
}
