package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"vedy/internal/dto"
	"vedy/internal/middleware"
	"vedy/internal/models"
	"vedy/internal/utils"

	"github.com/google/uuid"
)

type UserService interface {
	Register(ctx context.Context, phone string, email string, password string, organisation string, firstName string, middleName string, lastName string) (models.User, error)
	Profile(ctx context.Context, userId uuid.UUID) (models.User, error)
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Registration handler")

		w.Header().Set("Content-Type", "application/json")

		var req dto.RegisterRequest

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&req)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())

			utils.Response(w, 400, err.Error())

			return
		}

		user, err := h.service.Register(r.Context(), req.Phone, req.Email, req.Password, req.Organisation, req.FirstName, req.MiddleName, req.LastName)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println(err.Error())

			utils.Response(w, 400, err.Error())

			return
		}

		resStruct := dto.RegisterResponse{User: user, Code: 200, Message: "Success"}
		resBytes, err := json.Marshal(resStruct)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println(err.Error())

			utils.Response(w, 400, err.Error())

			return
		}

		_, err = w.Write(resBytes)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println(err.Error())

			utils.Response(w, 400, err.Error())

			return
		}
	}
}

func (h *UserHandler) Profile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Profile handler")
		w.Header().Set("Content-Type", "application/json")

		userId, err := middleware.GetUserIDFromContext(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 400, err.Error())
			return
		}

		user, err := h.service.Profile(r.Context(), userId)

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 400, err.Error())
			return
		}

		var res dto.ProfileResponse
		res.Email = user.Email
		res.Phone = user.Phone
		res.FirstName = user.FirstName
		res.MiddleName = user.MiddleName
		res.LastName = user.LastName
		res.Organisation = user.OrganisationName

		response, err := json.Marshal(&res)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 500, "Error with coding information to json")
			return
		}

		_, err = w.Write(response)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 500, "Error to write json")
			return
		}
	}
}
