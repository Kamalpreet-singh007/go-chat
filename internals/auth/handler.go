package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/Kamalpreet-singh007/go-chat/internals/store"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	store *store.UserStore
}

func NewHandler(store *store.UserStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Please fill all the fields", http.StatusBadRequest)
		return
	}

}

func (h *Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	c, faults := validateRegisterRequest(req)
	if len(faults) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": faults,
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	user := domain.User{
		Email:        c.Email,
		PasswordHash: string(hash),
		UserName:     c.UserName,
		DOB:          c.DOB,
	}
	user, err = h.store.CreateUser(r.Context(), user)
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

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]any{
			"error": msg,
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": user.ID, "username": user.UserName})
}
