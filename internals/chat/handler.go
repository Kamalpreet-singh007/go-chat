package chat

import (
	"math"
	"net/http"
	"strconv"

	"github.com/Kamalpreet-singh007/go-chat/internals/auth"
	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
)

type Handler struct {
	hub          *Hub
	messageStore *store.MessageStore
	roomStore    *store.RoomStore
	svc          *Service
}

func NewHandler(hub *Hub, messageStore *store.MessageStore, roomStore *store.RoomStore, svc *Service) *Handler {
	return &Handler{
		hub:          hub,
		messageStore: messageStore,
		roomStore:    roomStore,
		svc:          svc,
	}
}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var beforeID int64 = math.MaxInt64
	if b := q.Get("beforeID"); b != "" {
		v, err := strconv.ParseInt(b, 10, 64)
		if err != nil || v < 1 {
			domain.WriteError(w, http.StatusBadRequest, "invalid beforeID")
			return
		}
		beforeID = v
	}

	var limit int64 = 50
	if l := q.Get("limit"); l != "" {
		v, err := strconv.ParseInt(l, 10, 64)
		if err != nil || v < 1 {
			domain.WriteError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		if v > 100 {
			v = 100
		}
		limit = v
	}
	roomID, err := strconv.ParseInt(r.PathValue("roomID"), 10, 64)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "invalid room id")
		return
	}

	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}

	ok, err := h.roomStore.IsMember(r.Context(), roomID, user.ID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to check membership")
		return
	}
	if !ok {
		domain.WriteError(w, http.StatusForbidden, "Not a member of this room")
		return
	}

	messages := []domain.Message{}

	messages, err = h.messageStore.GetRoomHistory(r.Context(), roomID, user.ID, beforeID, limit)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get history")
		return
	}

	domain.WriteJSON(w, http.StatusOK, messages)
}

func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {

	q := r.URL.Query()

	var upToID int64 = math.MaxInt64
	if b := q.Get("upToID"); b != "" {
		v, err := strconv.ParseInt(b, 10, 64)
		if err != nil || v < 1 {
			domain.WriteError(w, http.StatusBadRequest, "invalid upToID")
			return
		}
		upToID = v
	}
	roomID, err := strconv.ParseInt(r.PathValue("roomID"), 10, 64)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "invalid room id")
		return
	}

	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}
	err = h.messageStore.MarkRead(r.Context(), roomID, user.ID, upToID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to mark read")
		return
	}
	w.WriteHeader(http.StatusOK)
}
