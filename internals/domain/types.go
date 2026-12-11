package domain

import (
	"time"
)

type ContextKey string

const UserContextKey ContextKey = "user"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	UserName     string
	DOB          time.Time
	CreatedAt    time.Time
}

type Room struct {
	ID          int64
	Name        string
	Description string
	AgeLimit    int64
	MemberLimit int64
	IsDM        bool
	CreatedAt   time.Time
}
type UserRoom struct {
	Room
	UnreadCount int64 `json:"unread_count"`
}
type Message struct {
	ID        int64
	RoomID    int64
	SenderID  int64
	Body      string
	CreatedAt time.Time
}
type Session struct {
	IDHash    []byte
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	UserName string `json:"name" `
	DOB      string `json:"dob"`
}
type CreateRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	AgeLimit    int    `json:"age_limit"`
	MemberLimit int    `json:"member_limit"`
	IsDM        bool   `json:"is_dm"`
}
