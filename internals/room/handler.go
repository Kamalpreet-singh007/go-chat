package room

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Kamalpreet-singh007/go-chat/internals/auth"
	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

type RoomStore interface {
	CreateRoom(ctx context.Context, req domain.CreateRoomRequest) (domain.Room, error)
	GetRoomByID(ctx context.Context, roomID int64) (domain.Room, error)
	AddMember(ctx context.Context, roomID int64, userID int64, isadmin bool) error
	RemoveMember(ctx context.Context, roomID int64, userID int64) error
	ListRooms(ctx context.Context, page, pageSize int64) ([]domain.Room, error)
	GetMemberCount(ctx context.Context, roomID int64) (int64, error)
	IsMember(ctx context.Context, roomID, userID int64) (bool, error)
	GetMemberIds(ctx context.Context, roomID int64) ([]int64, error)
	GetUserRooms(ctx context.Context, userID int64) ([]domain.UserRoom, error)
}

type Handler struct {
	roomStore RoomStore
}

func NewHandler(roomStore RoomStore) *Handler {
	return &Handler{roomStore: roomStore}
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateRoomRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.IsDM = false
	faults := ValidateRoom(&req)
	if len(faults) != 0 {
		domain.WriteFieldErrors(w, faults)
		return
	}
	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}
	room, err := h.roomStore.CreateRoom(r.Context(), req)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to create room")
		return
	}
	err = h.roomStore.AddMember(r.Context(), room.ID, user.ID, true)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to add user to room")
		return
	}
	domain.WriteJSON(w, http.StatusCreated, room)
}
func (h *Handler) JoinRoom(w http.ResponseWriter, r *http.Request) {

	roomID, err := strconv.ParseInt(r.PathValue("roomID"), 10, 64)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "invalid room id")
		return
	}
	room, err := h.roomStore.GetRoomByID(r.Context(), roomID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			domain.WriteError(w, http.StatusNotFound, "Room not found")
			return
		}
		domain.WriteError(w, http.StatusInternalServerError, "Failed to fetch room")
		return
	}
	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}
	ismember, err := h.roomStore.IsMember(r.Context(), roomID, user.ID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to check member")
		return
	}
	if ismember {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if room.IsDM {
		domain.WriteError(w, http.StatusNotFound, "room not found")
		return
	}
	count, err := h.roomStore.GetMemberCount(r.Context(), roomID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get member count")
		return
	}
	if count >= room.MemberLimit {
		domain.WriteError(w, http.StatusConflict, "Room is full")
		return
	}

	err = h.roomStore.AddMember(r.Context(), roomID, user.ID, false)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			domain.WriteError(w, http.StatusNotFound, "Room not found")
			return
		}
		domain.WriteError(w, http.StatusInternalServerError, "Failed to join room")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) LeaveRoom(w http.ResponseWriter, r *http.Request) {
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
	err = h.roomStore.RemoveMember(r.Context(), roomID, user.ID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to leave room")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetRoom(w http.ResponseWriter, r *http.Request) {
	roomID, err := strconv.ParseInt(r.PathValue("roomID"), 10, 64)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "invalid room id")
		return
	}
	room, err := h.roomStore.GetRoomByID(r.Context(), roomID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			domain.WriteError(w, http.StatusNotFound, "Room not found")
			return
		}
		domain.WriteError(w, http.StatusInternalServerError, "Failed to fetch room")
		return
	}
	if room.IsDM {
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
			domain.WriteError(w, http.StatusNotFound, "Room not found")
			return
		}
	}
	domain.WriteJSON(w, http.StatusOK, room)
}

func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var page int64 = 1
	var pagesize int64 = 20

	if p := q.Get("page"); p != "" {
		v, err := strconv.ParseInt(p, 10, 64)
		if err != nil || v < 1 {
			domain.WriteError(w, http.StatusBadRequest, "invalid page")
			return
		}
		page = v
	}

	if ps := q.Get("pagesize"); ps != "" {
		v, err := strconv.ParseInt(ps, 10, 64)
		if err != nil || v < 1 {
			domain.WriteError(w, http.StatusBadRequest, "invalid pagesize")
			return
		}
		if v > 100 {
			v = 100
		}
		pagesize = v
	}

	rooms, err := h.roomStore.ListRooms(r.Context(), page, pagesize)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to fetch rooms")
		return
	}
	domain.WriteJSON(w, http.StatusOK, rooms)
}

func (h *Handler) GetMyRooms(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromContext(r.Context())
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}

	rooms, err := h.roomStore.GetUserRooms(r.Context(), user.ID)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Failed to get rooms")
		return
	}
	domain.WriteJSON(w, http.StatusOK, rooms)
}
