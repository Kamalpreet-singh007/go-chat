package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"log"
	"net/http"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

func GetUserFromContext(ctx context.Context) (domain.User, error) {
	user, ok := ctx.Value(domain.UserContextKey).(domain.User)
	if !ok {
		return domain.User{}, errors.New("user not found in context")
	}
	return user, nil
}

func (h *Handler) RequireAuth(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session_id, err := r.Cookie("session")
		if err != nil {
			domain.WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		id_hash := sha256.Sum256([]byte(session_id.Value))
		session, err := h.sessionStore.Get(r.Context(), id_hash[:])
		if err != nil {
			if errors.Is(err, domain.ErrSessionNotFound) {
				domain.WriteError(w, http.StatusUnauthorized, "Unauthorized")
				log.Println(err)

				return
			}
			domain.WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		user, err := h.userStore.GetUser(r.Context(), int64(session.UserID))
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				domain.WriteError(w, http.StatusUnauthorized, "Unauthorized")

				return
			}
			domain.WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		ctx := context.WithValue(r.Context(), domain.UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}
