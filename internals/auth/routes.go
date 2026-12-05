package auth

import (
	"net/http"
)

func (h *Handler) RegisterAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", h.LoginUser)
	mux.HandleFunc("POST /api/auth/register", h.RegisterUser)
}
