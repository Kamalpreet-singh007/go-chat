package room

import (
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	protect := func(f http.HandlerFunc) http.Handler { return requireAuth(f) }

	mux.Handle("POST /api/rooms", protect(h.CreateRoom))
	mux.Handle("GET /api/rooms", protect(h.ListRooms))
	mux.Handle("GET /api/rooms/{roomID}", protect(h.GetRoom))
	mux.Handle("POST /api/rooms/{roomID}/join", protect(h.JoinRoom))
	mux.Handle("POST /api/rooms/{roomID}/leave", protect(h.LeaveRoom))
	mux.Handle("GET /api/me/rooms", protect(h.GetMyRooms))
}
