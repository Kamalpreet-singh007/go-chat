package chat

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	"github.com/gorilla/websocket"
)

type Client struct {
	hub          *Hub
	conn         *websocket.Conn
	userID       int64
	send         chan []byte
	messageStore *store.MessageStore
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = pongWait * 9 / 10 // must be less than pongWait
	maxMessageSize = 4096
)

func NewClient(h *Hub, conn *websocket.Conn, userId int64, ms *store.MessageStore) *Client {
	return &Client{
		hub:          h,
		conn:         conn,
		userID:       userId,
		send:         make(chan []byte, 250),
		messageStore: ms,
	}
}
func (c *Client) handleSendMessage(ev domain.IncomingEvent) {
	content := strings.TrimSpace(ev.Content)
	if content == "" {
		c.sendError("invalid message")
		return
	}
	if ev.RoomID < 1 {
		c.sendError("invalid room")
		return
	}
	if utf8.RuneCountInString(content) > 2000 {
		c.sendError("message too long")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := c.messageStore.SendMessageToRoom(ctx, domain.Message{
		RoomID:   ev.RoomID,
		SenderID: c.userID,
		Body:     content,
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotMember) {
			c.sendError("not a member of this room")
			return
		}
		log.Printf("save message: %v", err)
		c.sendError("failed to send message")
		return
	}
	c.hub.Broadcast(saved)
}

func (c *Client) trySend(data []byte) bool {
	select {
	case c.send <- data:
		return true
	default:
		return false
	}
}

func (c *Client) sendEvent(ev domain.OutgoingEvent) {
	data, err := json.Marshal(ev)
	if err != nil {
		log.Printf("marshal event: %v", err)
		return
	}
	c.trySend(data)
}

func (c *Client) sendError(msg string) {
	c.sendEvent(domain.OutgoingEvent{Type: "error", Error: msg})
}

func (c *Client) handleIncoming(raw []byte) {
	var incomingEvent domain.IncomingEvent
	if err := json.Unmarshal(raw, &incomingEvent); err != nil {
		c.sendError("invalid message")
		return
	}
	switch incomingEvent.Type {
	case "message":
		c.handleSendMessage(incomingEvent)

	default:
		c.sendError("unknown event type")
		return
	}
}

func (c *Client) readPump() {
	log.Println("read pump started")
	defer func() {
		log.Println("read pump stopped")
		c.hub.Unregister(c)
		c.conn.Close()
		log.Printf("ws closed: user %d", c.userID)

	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait)) // alive, push the deadline out
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			log.Println("error reading message:", err)
			return
		}

		c.handleIncoming(data)
	}
}

func (c *Client) writePump() {
	log.Println("write pump started")
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		log.Println("write pump stopped")
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok { // channel closed
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Println("error writing message:", err)
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Println("error writing message:", err)
				return
			}
		}
	}
}
