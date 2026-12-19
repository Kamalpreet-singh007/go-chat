package chat

import (
	"log"
	"net/http"

	"github.com/Kamalpreet-singh007/go-chat/internals/auth"
	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// nil CheckOrigin = same-origin only. Fine for now; for a frontend
	// on another origin, compare r.Header.Get("Origin") to an allowlist.
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to Get User")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := NewClient(h.hub, conn, user.ID, h.svc)
	if !h.hub.Register(client) {
		conn.Close()
		return
	}
	log.Printf("ws connected: user %d", user.ID)

	go client.readPump()
	go client.writePump()
}
