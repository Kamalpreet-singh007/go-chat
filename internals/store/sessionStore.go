package store

import(
	"context"
	"database/sql"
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

func (s *SessionStore) Get(ctx context.Context, idHash []byte) (domain.Session, error) {
	var sess domain.Session
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id, created_at, expires_at
		   FROM sessions
		  WHERE id_hash = $1 AND expires_at > now()`, idHash).
		Scan(&sess.UserID, &sess.CreatedAt, &sess.ExpiresAt)
	if err == sql.ErrNoRows {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	sess.IDHash = idHash
	return sess, err
}

func(s * SessionStore) DeleteSession(ctx context.Context, idHash []byte)error{
	_,err := s.db.ExecContext(ctx,
		`DELETE 
		FROM sessions
		WHERE  id_hash = $1`,idHash)
	return err

}