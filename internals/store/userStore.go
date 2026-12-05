package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

const userColumns = `id, email, username, dob, password_hash, created_at`

func (u *UserStore) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	row := u.db.QueryRowContext(ctx, `Insert into users(email,username,dob,password_hash)
	values($1,$2,$3,$4) returning id,created_at`, user.Email, user.UserName, user.DOB, user.PasswordHash)
	err := row.Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_email_key":
				return domain.User{}, domain.ErrEmailTaken
			case "users_username_idx":
				return domain.User{}, domain.ErrUsernameTaken
			}
		}
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (u *UserStore) GetUser(ctx context.Context, id int64) (domain.User, error) {
	row := u.db.QueryRowContext(ctx, "Select "+userColumns+" from Users where id = $1", id)
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.UserName, &user.DOB, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	return user, nil
}

func (u *UserStore) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	row := u.db.QueryRowContext(ctx, "select "+userColumns+" from users where email = $1", email)
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.UserName, &user.DOB, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	return user, nil
}

func (u *UserStore) GetUserByName(ctx context.Context, name string) (domain.User, error) {
	row := u.db.QueryRowContext(ctx, "select "+userColumns+" from users where username = $1", name)
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.UserName, &user.DOB, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	return user, nil
}
