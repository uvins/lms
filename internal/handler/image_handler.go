package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"vedy/internal/dto"
	"vedy/internal/middleware"
	"vedy/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ImageService interface {
	SaveImage(image *models.Image) error
	GenerateSlug(filename string) string
	GetImageByID(id uuid.UUID) (*models.Image, error)
	GetImageBySlug(slug string) (*models.Image, error)
}

type ImageHandler struct {
	service    ImageService
	uploadDir  string // Абсолютный путь на диске (C:/Users/.../uploads)
	publicPath string // Публичный путь для URL (/uploads)
}

func NewImageHandler(service ImageService, uploadDir, publicPath string) *ImageHandler {
	// Создаем папку для загрузок, если ее нет
	os.MkdirAll(uploadDir, 0755)
	return &ImageHandler{
		service:    service,
		uploadDir:  uploadDir,
		publicPath: publicPath,
	}
}

func (h *ImageHandler) UploadImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId, err := middleware.GetUserIDFromContext(r.Context())

		// Парсим multipart форму
		err = r.ParseMultipartForm(10 << 20) // 10 MB
		if err != nil {
			http.Error(w, "Не удалось разобрать форму", http.StatusBadRequest)
			return
		}

		// Получаем файл
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Файл не найден", http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Проверяем расширение файла
		ext := strings.ToLower(filepath.Ext(header.Filename))
		allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
		validExt := false
		for _, allowed := range allowedExts {
			if ext == allowed {
				validExt = true
				break
			}
		}
		if !validExt {
			http.Error(w, "Неподдерживаемый формат изображения", http.StatusBadRequest)
			return
		}

		// Генерируем уникальное имя файла
		slug := h.service.GenerateSlug(header.Filename)
		filename := slug + ext

		// АБСОЛЮТНЫЙ путь на диске
		absolutePath := filepath.Join(h.uploadDir, filename)
		// ОТНОСИТЕЛЬНЫЙ путь для БД (только имя файла)
		relativePath := filename
		// Публичный URL для доступа
		publicURL := h.publicPath + "/" + filename

		// Сохраняем файл на диск
		dst, err := os.Create(absolutePath)
		if err != nil {
			http.Error(w, "Не удалось создать файл", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Не удалось сохранить файл", http.StatusInternalServerError)
			return
		}

		// Создаем объект изображения
		image := &models.Image{
			ID:         uuid.New(),
			Name:       header.Filename,
			Slug:       slug,
			URL:        publicURL,    // Публичный URL: /uploads/filename.jpg
			PathToFile: absolutePath, // Абсолютный путь: C:/Users/.../uploads/filename.jpg
			UploadedBy: &userId,
		}

		// Сохраняем в БД
		if err := h.service.SaveImage(image); err != nil {
			// Удаляем файл, если не удалось сохранить в БД
			os.Remove(absolutePath)
			http.Error(w, "Ошибка при сохранении в базу данных", http.StatusInternalServerError)
			return
		}

		// Подготавливаем ответ
		response := dto.UploadImageResponse{
			Message: "Изображение успешно загружено",
			Image: dto.ImageResponse{
				ID:         image.ID,
				Name:       image.Name,
				Slug:       image.Slug,
				URL:        image.URL,    // Публичный URL
				PathToFile: relativePath, // Только относительный путь для фронтенда
				UploadedBy: image.UploadedBy,
				CreatedAt:  image.CreatedAt,
			},
			Path: relativePath, // Относительный путь для фронтенда
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

func (h *ImageHandler) GetImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		if idStr == "" {
			http.Error(w, "ID изображения не указан", http.StatusBadRequest)
			return
		}

		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, "Некорректный ID", http.StatusBadRequest)
			return
		}

		image, err := h.service.GetImageByID(id)
		if err != nil {
			http.Error(w, "Изображение не найдено", http.StatusNotFound)
			return
		}

		response := dto.ImageResponse{
			ID:         image.ID,
			Name:       image.Name,
			Slug:       image.Slug,
			URL:        image.URL,
			PathToFile: filepath.Base(image.PathToFile), // Только имя файла
			UploadedBy: image.UploadedBy,
			CreatedAt:  image.CreatedAt,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

func (h *ImageHandler) GetImageURL() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := chi.URLParam(r, "slug")
		if slug == "" {
			http.Error(w, "Slug изображения не указан", http.StatusBadRequest)
			return
		}

		image, err := h.service.GetImageBySlug(slug)
		if err != nil {
			http.Error(w, "Изображение не найдено", http.StatusNotFound)
			return
		}

		// Возвращаем только публичный URL и относительный путь
		response := map[string]string{
			"url":        image.URL,                       // Публичный URL: /uploads/filename.jpg
			"path":       filepath.Base(image.PathToFile), // Только имя файла
			"public_url": h.publicPath + "/" + filepath.Base(image.PathToFile),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}
