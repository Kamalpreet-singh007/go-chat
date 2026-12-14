package chat

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
)

type Hub struct {
	mu        sync.RWMutex
	clients   map[int64]map[*Client]struct{}
	roomStore *store.RoomStore
}

func NewHub(roomStore *store.RoomStore) *Hub {
	return &Hub{
		clients:   make(map[int64]map[*Client]struct{}),
		roomStore: roomStore,
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*Client]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	set, ok := h.clients[c.userID]
	if !ok {
		return
	}
	if _, ok := set[c]; !ok {
		return
	}
	delete(set, c)
	if len(set) == 0 {
		delete(h.clients, c.userID)
	}
	close(c.send)
}

func (h *Hub) Broadcast(msg domain.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ids, err := h.roomStore.GetMemberIds(ctx, msg.RoomID)
	if err != nil {
		log.Printf("broadcast: get members of room %d: %v", msg.RoomID, err)
		return
	}

	data, err := json.Marshal(domain.OutgoingEvent{
		Type:    "message",
		Message: msg,
	})
	if err != nil {
		log.Printf("broadcast: marshal message %d: %v", msg.ID, err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range ids {
		for c := range h.clients[id] {
			if !c.trySend(data) {
				log.Printf("broadcast: buffer full, dropped message %d for user %d", msg.ID, id)
			}
		}
	}
}
