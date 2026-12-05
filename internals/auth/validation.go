package auth

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

type cleanRegister struct {
	Email    string
	UserName string
	Password string
	DOB      time.Time
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeUserName(username string) string {
	return strings.TrimSpace(username)
}
func validateUserName(username string) error {
	if len(username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if len(username) > 32 {
		return errors.New("username must not exceed 32 characters")
	}
	return nil
}
func validateEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
func validatePassword(password string) error {
	if len(password) < 12 {
		return errors.New("password must be at least 12 bytes")
	}
	if len(password) > 72 {
		return errors.New("password must not exceed 72 bytes")
	}
	return nil
}

func validateRegisterRequest(req domain.RegisterRequest) (cleanRegister, map[string]string) {
	faults := make(map[string]string)

	c := cleanRegister{
		Email:    normalizeEmail(req.Email),
		UserName: normalizeUserName(req.UserName),
		Password: req.Password,
	}
	if c.Email == "" {
		faults["email"] = "Email is required"
	} else if !validateEmail(c.Email) {
		faults["email"] = "Invalid email address"
	}
	if c.Password == "" {
		faults["password"] = "Password is required"
	} else if err := validatePassword(c.Password); err != nil {
		faults["password"] = err.Error()
	}

	if c.UserName == "" {
		faults["username"] = "Username is required"
	} else if err := validateUserName(c.UserName); err != nil {
		faults["username"] = err.Error()
	}

	if req.DOB == "" {
		faults["dob"] = "Date of birth is required"
	} else if dob, err := time.Parse("2006-01-02", req.DOB); err != nil {
		faults["dob"] = "Expected YYYY-MM-DD"
	} else if dob.After(time.Now()) {
		faults["dob"] = "Date of birth can't be in the future"
	} else {
		c.DOB = dob
	}

	return c, faults
}
