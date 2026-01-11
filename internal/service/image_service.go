package service

import (
	"path/filepath"
	"strings"
	"time"
	"vedy/internal/models"

	"github.com/google/uuid"
)

type ImageRepository interface {
	CreateImage(image *models.Image) error
	GetImageByID(id uuid.UUID) (*models.Image, error)
	GetImageBySlug(slug string) (*models.Image, error)
}

type ImageService struct {
	repo ImageRepository
}

func NewImageService(repo ImageRepository) *ImageService {
	return &ImageService{repo: repo}
}

// SaveImage сохраняет информацию об изображении
func (s *ImageService) SaveImage(image *models.Image) error {
	// Устанавливаем временные метки
	now := time.Now()
	image.CreatedAt = now
	image.UpdatedAt = now

	// Сохраняем в БД
	return s.repo.CreateImage(image)
}

// GenerateSlug генерирует уникальный слаг для файла
func (s *ImageService) GenerateSlug(filename string) string {
	// Убираем расширение файла
	name := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Заменяем пробелы и специальные символы на дефисы
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")

	// Оставляем только буквы, цифры и дефисы
	var result strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}

	// Добавляем UUID для уникальности
	slug := result.String()
	if slug == "" {
		slug = "image"
	}

	return slug + "-" + uuid.New().String()[:8]
}

// GetImageByID получает изображение по ID
func (s *ImageService) GetImageByID(id uuid.UUID) (*models.Image, error) {
	return s.repo.GetImageByID(id)
}

// GetImageBySlug получает изображение по слагу
func (s *ImageService) GetImageBySlug(slug string) (*models.Image, error) {
	return s.repo.GetImageBySlug(slug)
}
