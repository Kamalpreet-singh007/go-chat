package chat

import (
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/gorilla/websocket"
)

type Client struct {
	userID int64
	send   chan []byte
	done   chan struct{}
	hub    *Hub
	conn   *websocket.Conn
	svc    *Service
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = pongWait * 9 / 10 // must be less than pongWait
	maxMessageSize = 4096
)

func describe(err error) string {
	switch {
	case errors.Is(err, domain.ErrNotMember):
		return "not a member of this room"
	default:
		return "failed to send message"
	}
}

func NewClient(h *Hub, conn *websocket.Conn, userId int64, svc *Service) *Client {
	return &Client{
		hub:    h,
		conn:   conn,
		userID: userId,
		send:   make(chan []byte, 250),
		done:   make(chan struct{}),
		svc:    svc,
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

	if !c.svc.Send(c.userID, ev.RoomID, content, func(err error) {
		c.sendError(describe(err))
	}) {
		c.sendError("failed to send message")
	}

}
func (c *Client) trySend(data []byte) bool {
	select {
	case <-c.done:
		return false
	default:
	}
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
		case msg := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Println("error writing message:", err)
				return
			}
		case <-c.done:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			c.conn.WriteMessage(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			return

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Println("error writing message:", err)
				return
			}
		}
	}
}
