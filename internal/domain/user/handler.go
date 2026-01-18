package user

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"vedy/internal/middleware"
	"vedy/internal/shared/utils"

	"github.com/google/uuid"
)

type Service interface {
	Register(ctx context.Context, phone, email, password, organisation, firstName, middleName, lastName string) (User, error)
	Profile(ctx context.Context, userId uuid.UUID) (User, error)
}

type UserHandler struct {
	service Service
}

func NewUserHandler(service Service) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Registration handler")

		w.Header().Set("Content-Type", "application/json")

		var req RegisterRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.Response(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}
		defer r.Body.Close()

		// Валидация
		if req.Email == "" || req.Password == "" {
			utils.Response(w, http.StatusBadRequest, "Email and password are required")
			return
		}

		u, err := h.service.Register(r.Context(), req.Phone, req.Email, req.Password,
			req.Organisation, req.FirstName, req.MiddleName, req.LastName)
		if err != nil {
			utils.Response(w, http.StatusBadRequest, "Registration failed: "+err.Error())
			return
		}

		resp := RegisterResponse{
			User:    u,
			Code:    http.StatusOK,
			Message: "User registered successfully",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	}
}

func (h *UserHandler) Profile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Profile handler")
		w.Header().Set("Content-Type", "application/json")

		userId, err := middleware.GetUserIDFromContext(r.Context())
		if err != nil {
			utils.Response(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		u, err := h.service.Profile(r.Context(), userId)
		if err != nil {
			utils.Response(w, http.StatusBadRequest, "Failed to get profile: "+err.Error())
			return
		}

		resp := ProfileResponse{
			Email:        u.Email,
			Phone:        u.Phone,
			FirstName:    u.FirstName,
			MiddleName:   u.MiddleName,
			LastName:     u.LastName,
			Organisation: u.OrganisationName,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err = json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	}
}
