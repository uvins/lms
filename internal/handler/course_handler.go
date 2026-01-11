package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"vedy/internal/dto"
	"vedy/internal/middleware"
	"vedy/internal/models"
	"vedy/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CourseService interface {
	Create(ctx context.Context, name string, shortDescription string, fullDescription string, organisation string, logoImageId uuid.UUID, userId uuid.UUID) (models.Course, error)
	GetCourseForUser(ctx context.Context, userId uuid.UUID, courseId uuid.UUID) (models.Course, error)
}

type CourseHandler struct {
	service CourseService
}

func NewCourseHandler(service CourseService) *CourseHandler {
	return &CourseHandler{
		service: service,
	}
}

func (h *CourseHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		authorId, err := middleware.GetUserIDFromContext(r.Context())
		if err != nil {
			utils.Response(w, http.StatusUnauthorized, "unauthorized")
		}

		var req dto.CreateCourseRequest

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err = decoder.Decode(&req)
		if err != nil {
			utils.Response(w, 401, "Data not valid")
			return
		}

		course, err := h.service.Create(r.Context(), req.Name, req.ShortDescription, req.FullDescription, req.OrganisationName, req.LogoImageId, authorId)

		if err != nil {
			utils.Response(w, 401, err.Error())
			return
		}
		courseBytes, err := json.Marshal(course)
		if err != nil {
			utils.Response(w, 401, err.Error())
		}

		w.Write(courseBytes)
	}
}

func (h *CourseHandler) GetCourseForUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		userId, err := middleware.GetUserIDFromContext(r.Context())
		if err != nil {
			utils.Response(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		courseIdString := chi.URLParam(r, "courseId")
		courseId, err := uuid.Parse(courseIdString)
		if err != nil {
			utils.Response(w, 400, "Error with parsing course id")
			return
		}

		course, err := h.service.GetCourseForUser(r.Context(), userId, courseId)
		if err != nil {
			if err.Error() == "course not found" {
				utils.Response(w, 404, err.Error())
				return
			}
			utils.Response(w, 401, err.Error())
			return
		}
		courseBytes, err := json.Marshal(course)

		if err != nil {
			utils.Response(w, 401, err.Error())
			return
		}

		w.Write(courseBytes)
	}
}
