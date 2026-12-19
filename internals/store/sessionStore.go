package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

type SessionStore struct {
	db *sql.DB
}

func NewSessionStore(db *sql.DB) *SessionStore {
	return &SessionStore{db: db}
}

func (s *SessionStore) CreateSession(ctx context.Context, session domain.Session) (domain.Session, error) {
	row := s.db.QueryRowContext(ctx, "Insert into sessions(id_hash, user_id, created_at, expires_at) values($1, $2, $3, $4) returning id_hash, user_id, created_at, expires_at", session.IDHash, session.UserID, session.CreatedAt, session.ExpiresAt)
	err := row.Scan(&session.IDHash, &session.UserID, &session.CreatedAt, &session.ExpiresAt)
	if err != nil {
		return domain.Session{}, err
	}
	return session, nil
}

func (s *SessionStore) Get(ctx context.Context, idHash []byte) (domain.Session, domain.User, error) {
	var sess domain.Session
	var user domain.User
	err := s.db.QueryRowContext(ctx,
		`SELECT s.user_id, s.created_at, s.expires_at, u.id, u.username, u.email, u.dob, u.created_at
		   FROM sessions s
		   JOIN users u
		   ON s.user_id = u.id
		  WHERE s.id_hash = $1 AND s.expires_at > now()`, idHash).
		Scan(&sess.UserID, &sess.CreatedAt, &sess.ExpiresAt, &user.ID, &user.UserName, &user.Email, &user.DOB, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Session{}, domain.User{}, domain.ErrSessionNotFound
		}
		return domain.Session{}, domain.User{}, err
	}
	sess.IDHash = idHash
	return sess, user, nil
}

func (s *SessionStore) DeleteSession(ctx context.Context, idHash []byte) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE 
		FROM sessions
		WHERE  id_hash = $1`, idHash)
	return err

}
