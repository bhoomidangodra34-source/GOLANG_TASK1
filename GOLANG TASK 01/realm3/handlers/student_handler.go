package handlers

import (
	"encoding/json"
	"net/http"

	"layered-api/models"
	"layered-api/services"
)

type StudentHandler struct {
	svc services.StudentService
}

func NewStudentHandler(svc services.StudentService) *StudentHandler {
	return &StudentHandler{svc: svc}
}

func (h *StudentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var s models.Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	created, err := h.svc.Create(s)
	if err != nil {
		handleError(w, err)
		return
	}
	sendSuccess(w, http.StatusCreated, created)
}

func (h *StudentHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	students, err := h.svc.GetAll()
	if err != nil {
		handleError(w, err)
		return
	}
	sendSuccess(w, http.StatusOK, students)
}

func (h *StudentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.GetByID(r.PathValue("id"))
	if err != nil {
		handleError(w, err)
		return
	}
	sendSuccess(w, http.StatusOK, s)
}

func (h *StudentHandler) Update(w http.ResponseWriter, r *http.Request) {
	var s models.Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	updated, err := h.svc.Update(r.PathValue("id"), s)
	if err != nil {
		handleError(w, err)
		return
	}
	sendSuccess(w, http.StatusOK, updated)
}

func (h *StudentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.PathValue("id")); err != nil {
		handleError(w, err)
		return
	}
	sendSuccess(w, http.StatusOK, map[string]string{"message": "deleted"})
}
