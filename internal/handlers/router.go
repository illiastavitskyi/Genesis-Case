package handlers

import "net/http"

func RegisterRoutes(h *Handler) {
	http.HandleFunc("/api/subscribe", h.Subscribe)
	http.HandleFunc("/api/confirm/", h.Confirm)
	http.HandleFunc("/api/unsubscribe/", h.Unsubscribe)
	http.HandleFunc("/api/subscriptions", h.GetUserSubscriptions)

}
