package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"se-case/internal/service"
)

type Handler struct {
	service *service.Service
}

type SubscribeRequest struct {
	Email string `json:"email"`
	Repo  string `json:"repo"`
}

func CreateHandler(s *service.Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "error method not allowed", http.StatusBadRequest)
		return
	}

	var req SubscribeRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	err = h.service.Subsrcibe(r.Context(), req.Email, req.Repo)

	switch {
	case errors.Is(err, service.ErrInvalidData):
		http.Error(w, "error invalid data", http.StatusBadRequest)
	case errors.Is(err, service.ErrRepositoryNotFound):
		http.Error(w, "your repository not found", http.StatusNotFound)
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusOK)

}
