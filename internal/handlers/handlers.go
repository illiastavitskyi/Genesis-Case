package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"se-case/internal/githubapi"
	"se-case/internal/service"
	"strings"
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

	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" || r.Header.Get("Content-Type") == "multipart/form-data" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		req.Email = r.FormValue("email")
		req.Repo = r.FormValue("repo")
	} else {
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
	}

	err := h.service.Subsrcibe(r.Context(), req.Email, req.Repo)

	switch {
	case errors.Is(err, service.ErrAlreadySubscribed):
		http.Error(w, "email already subscribed to this repository", http.StatusConflict)
		return
	case errors.Is(err, service.ErrInvalidData):
		http.Error(w, "error invalid data", http.StatusBadRequest)
		return
	case errors.Is(err, service.ErrRepositoryNotFound):
		http.Error(w, "your repository not found", http.StatusNotFound)
		return
	case errors.Is(err, githubapi.ErrNotFound):
		http.Error(w, "repository not found", http.StatusNotFound)
		return
	case errors.Is(err, githubapi.ErrRateLimit):
		http.Error(w, "github rate limit", http.StatusTooManyRequests)
		return
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "error method not allowed", http.StatusBadRequest)
		return
	}

	token := strings.TrimPrefix(r.URL.Path, "/api/confirm/")

	if token == "" {
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}

	err := h.service.ConfirmSubscription(r.Context(), token)

	if errors.Is(err, service.TokenNotFound) {
		http.Error(w, "token not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "error method not allowed", http.StatusBadRequest)
		return
	}

	token := strings.TrimPrefix(r.URL.Path, "/api/unsubscribe/")

	if token == "" {
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}

	err := h.service.Unsubscribe(r.Context(), token)

	if errors.Is(err, service.TokenNotFound) {
		http.Error(w, "token not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (h *Handler) GetUserSubscriptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	email := r.URL.Query().Get("email")
	_, err := mail.ParseAddress(email)
	if err != nil {
		http.Error(w, "invalid email", http.StatusBadRequest)
		return
	}

	subs, err := h.service.GetAllSubscriptions(r.Context(), email)

	if err != nil {
		http.Error(w, "can't find your subscriptions", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(subs)

}
