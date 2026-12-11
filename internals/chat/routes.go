package chat

import (
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	protect := func(f http.HandlerFunc) http.Handler { return requireAuth(f) }

	mux.Handle("Post /rooms/{roomID}/read", protect(h.MarkRead))
	mux.Handle("GET /rooms/{roomID}/messages", protect(h.GetHistory))

}
