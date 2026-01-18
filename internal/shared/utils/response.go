package utils

import (
	"encoding/json"
	"net/http"
	"vedy/internal/shared/dto"
)

func Response(w http.ResponseWriter, code int, message string) {
	response := &dto.Response{
		Code:    code,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")

	badResponseJSON, _ := json.Marshal(response)
	w.Write(badResponseJSON)
}
