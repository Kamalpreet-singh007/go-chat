package room

import (
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	protect := func(f http.HandlerFunc) http.Handler { return requireAuth(f) }

	mux.Handle("POST /rooms", protect(h.CreateRoom))
	mux.Handle("GET /rooms", protect(h.ListRooms))
	mux.Handle("GET /rooms/{roomID}", protect(h.GetRoom))
	mux.Handle("POST /rooms/{roomID}/join", protect(h.JoinRoom))
	mux.Handle("POST /rooms/{roomID}/leave", protect(h.LeaveRoom))
	mux.Handle("GET /me/rooms", protect(h.GetMyRooms))
}
