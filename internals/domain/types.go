package domain

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	UserName     string
	DOB          time.Time
	CreatedAt    time.Time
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
