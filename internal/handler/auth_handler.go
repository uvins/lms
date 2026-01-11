package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"vedy/internal/dto"
	"vedy/internal/utils"
)

type AuthService interface {
	AuthWithEmail(ctx context.Context, email string, password string) (dto.AuthResponse, error)
	AuthWithPhone(ctx context.Context, phone string, password string) (dto.AuthResponse, error)
	Refresh(ctx context.Context, token string) (dto.AuthResponse, error)
	Logout(ctx context.Context, refreshToken string) error
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) AuthWithEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("User auth with email handler")

		w.Header().Set("Content-Type", "application/json")

		var req dto.AuthWithEmailRequest

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&req)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 400, "Error with decoding information from json")
			return
		}

		authResp, err := h.service.AuthWithEmail(r.Context(), req.Email, req.Password)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 400, err.Error())
			return
		}

		resp, err := json.Marshal(authResp)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 500, "Error with coding information to json")
			return
		}

		_, err = w.Write(resp)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 500, "Error to write json")
			return
		}
	}
}

func (h *AuthHandler) AuthWithPhone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("User auth with phone handler")

		w.Header().Set("Content-Type", "application/json")

		var req dto.AuthWithPhoneRequest

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&req)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 400, "Error with decoding information from json")
			return
		}

		authResp, err := h.service.AuthWithPhone(r.Context(), req.Phone, req.Password)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 400, "Error with logining with phone")
			return
		}

		resp, err := json.Marshal(authResp)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 500, "Error with coding information to json")
			return
		}

		_, err = w.Write(resp)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 500, "Error to write json")
			return
		}
	}
}

func (h *AuthHandler) Logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var token struct{ Token string }

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&token)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 400, "Error with decoding information from json")
			return
		}

		err = h.service.Logout(r.Context(), token.Token)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println("Error occurred: " + err.Error())
			utils.Response(w, 500, "Error with logout")
			return
		}

		w.WriteHeader(http.StatusOK)
		utils.Response(w, 200, "Successfully logged out")
	}
}

func (h *AuthHandler) Refresh() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var refreshToken dto.RefreshRequest

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()
		if err := decoder.Decode(&refreshToken); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 400, err.Error())
			return
		}

		refresh, err := h.service.Refresh(r.Context(), refreshToken.RefreshToken)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 400, err.Error())
			return
		}

		refreshJSON, err := json.Marshal(refresh)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			utils.Response(w, 400, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		_, err = w.Write(refreshJSON)
		if err != nil {
			utils.Response(w, 500, err.Error())
			return
		}
	}
}
