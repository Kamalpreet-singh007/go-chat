package chat

import (
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	protect := func(f http.HandlerFunc) http.Handler { return requireAuth(f) }

	mux.Handle("POST /api/rooms/{roomID}/read", protect(h.MarkRead))
	mux.Handle("GET /api/rooms/{roomID}/messages", protect(h.GetHistory))
	mux.Handle("GET /api/ws", protect(h.ServeWS))

}
