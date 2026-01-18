package image

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ImageService struct {
	repo Repository
}

func NewImageService(repo Repository) *ImageService {
	return &ImageService{repo: repo}
}

func (s *ImageService) SaveImage(image Image) error {
	now := time.Now()
	image.CreatedAt = now
	image.UpdatedAt = now

	return s.repo.CreateImage(&image)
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
func (s *ImageService) GetImageByID(id uuid.UUID) (*Image, error) {
	return s.repo.GetImageByID(id)
}

// GetImageBySlug получает изображение по слагу
func (s *ImageService) GetImageBySlug(slug string) (*Image, error) {
	return s.repo.GetImageBySlug(slug)
}
