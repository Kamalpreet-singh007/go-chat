package auth

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	"golang.org/x/crypto/bcrypt"
)

type CachedSessionStore interface {
	CreateSession(ctx context.Context, session domain.Session) (domain.Session, error)
	Get(ctx context.Context, idHash []byte) (domain.Session, domain.User, error)
	DeleteSession(ctx context.Context, idHash []byte) error
}

type Handler struct {
	userStore    *store.UserStore
	sessionStore CachedSessionStore
}

func NewHandler(userStore *store.UserStore, sessionStore CachedSessionStore) *Handler {
	return &Handler{userStore: userStore, sessionStore: sessionStore}
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	user, err := h.userStore.GetUserByEmail(r.Context(), normalizeEmail(req.Email))
	if err != nil {
		domain.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		domain.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, hash, err := CreateSession()
	if err != nil {
		log.Printf("create session: %v", err)
		domain.WriteError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	session := domain.Session{
		IDHash:    hash,
		UserID:    user.ID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	session, err = h.sessionStore.CreateSession(r.Context(), session)
	if err != nil {
		log.Printf("create session: %v", err)
		domain.WriteError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	cookie := &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie)
	domain.WriteJSON(w, http.StatusOK, map[string]any{"message": "Logged in successfully", "user": user})

}

func (h *Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		domain.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	c, faults := validateRegisterRequest(req)
	if len(faults) > 0 {
		domain.WriteFieldErrors(w, faults)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	user := domain.User{
		Email:        c.Email,
		PasswordHash: string(hash),
		UserName:     c.UserName,
		DOB:          c.DOB,
	}
	user, err = h.userStore.CreateUser(r.Context(), user)
	if err != nil {
		var msg string
		var status int
		switch {
		case errors.Is(err, domain.ErrUsernameTaken):
			msg = "username already taken"
			status = http.StatusConflict
		case errors.Is(err, domain.ErrEmailTaken):
			msg = "email already taken"
			status = http.StatusConflict
		default:
			msg = "internal server error"
			status = http.StatusInternalServerError
			log.Printf("create user: %v", err)
		}

		domain.WriteError(w, status, msg)
		return
	}
	domain.WriteJSON(w, http.StatusCreated, map[string]any{"id": user.ID, "username": user.UserName})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	session_id, err := r.Cookie("session")
	if err != nil {
		w.WriteHeader(http.StatusOK)
		domain.WriteJSON(w, http.StatusOK, map[string]string{"message": "already logged out"})
		return
	}
	idHash := sha256.Sum256([]byte(session_id.Value))

	err = h.sessionStore.DeleteSession(r.Context(), idHash[:])
	if err != nil {
		domain.WriteError(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusOK)
}
