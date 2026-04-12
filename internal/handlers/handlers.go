package handlers

import "se-case/internal/service"

type Handler struct {
	service *service.Service
}

func CreateHandler(s *service.Service) *Handler {
	return &Handler{service: s}
}
