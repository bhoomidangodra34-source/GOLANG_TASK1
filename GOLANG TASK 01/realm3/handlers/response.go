package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"layered-api/models"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func sendSuccess(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"success": true, "data": data})
}

func sendError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"success": false, "error": msg})
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidInput), errors.Is(err, models.ErrInvalidID):
		sendError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrNotFound):
		sendError(w, http.StatusNotFound, err.Error())
	default:
		sendError(w, http.StatusInternalServerError, "internal server error")
	}
}
