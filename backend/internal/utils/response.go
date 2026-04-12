package utils

import (
	"encoding/json"
	"net/http"

	"taskflow/internal/models"
)

func Success(w http.ResponseWriter, status int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

func Error(w http.ResponseWriter, status int, message string, fields map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(models.APIResponse{
		Success: false,
		Data:    []map[string]string{},
		Message: message,
	})
}
