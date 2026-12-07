package domain

import (
	"errors"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrUsernameTaken = errors.New("username taken")
	ErrEmailTaken    = errors.New("email taken")
	ErrNotMember     = errors.New("not a member of the room")
	ErrSessionNotFound = errors.New("session not found")
)
