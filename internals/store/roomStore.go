package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

type RoomStore struct {
	db *sql.DB
}

func NewRoomStore(db *sql.DB) *RoomStore { return &RoomStore{db: db} }

func (r *RoomStore) CreateRoom(ctx context.Context, req domain.CreateRoomRequest) (domain.Room, error) {
	var room domain.Room
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO rooms (name, description, age_limit, member_limit, is_dm)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, age_limit, member_limit, is_dm, created_at`,
		req.Name, req.Description, req.AgeLimit, req.MemberLimit, req.IsDM,
	).Scan(&room.ID, &room.Name, &room.Description, &room.AgeLimit, &room.MemberLimit, &room.IsDM, &room.CreatedAt)
	if err != nil {
		return domain.Room{}, err
	}
	return room, nil
}
func (r *RoomStore) GetRoomByID(ctx context.Context, roomID int64) (domain.Room, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, age_limit, member_limit, is_dm, created_at
		FROM rooms
		WHERE id = $1`, roomID)
	var room domain.Room
	err := row.Scan(&room.ID, &room.Name, &room.Description, &room.AgeLimit, &room.MemberLimit, &room.IsDM, &room.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Room{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Room{}, err
	}
	return room, nil
}

func (r *RoomStore) AddMember(ctx context.Context, roomID int64, userID int64, isadmin bool) error {
	_, err := r.db.ExecContext(ctx, `insert into room_members (room_id, user_id, is_admin) values($1, $2, $3) on conflict do nothing`, roomID, userID, isadmin)
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) && pgerr.Code == "23503" {
		return domain.ErrNotFound
	}
	return err
}
func (r *RoomStore) RemoveMember(ctx context.Context, roomID int64, userID int64) error {
	_, err := r.db.ExecContext(ctx, `
	DELETE
	FROM room_members 
	WHERE room_id = $1 AND user_id =$2`, roomID, userID)

	return err
}

func (r *RoomStore) ListRooms(ctx context.Context, page, pageSize int64) ([]domain.Room, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `
        SELECT id, name, description, age_limit, member_limit, is_dm, created_at
        FROM rooms
        ORDER BY id
        LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := []domain.Room{}
	for rows.Next() {
		var room domain.Room
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.AgeLimit, &room.MemberLimit, &room.IsDM, &room.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *RoomStore) GetMemberCount(ctx context.Context, roomID int64) (int64, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) 
		FROM room_members 
		WHERE room_id = $1`, roomID)
	var count int64
	err := row.Scan(&count)
	if err != nil {
		return -1, err
	}
	return count, nil
}
func (r *RoomStore) IsMember(ctx context.Context, roomID, userID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM room_members WHERE room_id = $1 AND user_id = $2)`,
		roomID, userID).Scan(&exists)
	return exists, err
}

func (r *RoomStore) GetUserRooms(ctx context.Context, userID int64) ([]domain.UserRoom, error) {
	rows, err := r.db.QueryContext(ctx, `
        select r.id, r.name, r.description, r.age_limit, r.member_limit, r.is_dm, r.created_at,
        count(m.id) as unread
		from room_members rm
		join rooms r on r.id = rm.room_id
		left join messages m
			on m.room_id = rm.room_id and m.id > rm.last_read_message_id
		where rm.user_id = $1
		group by r.id
		order by r.id
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := []domain.UserRoom{}
	for rows.Next() {
		var room domain.UserRoom
		err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.AgeLimit, &room.MemberLimit, &room.IsDM, &room.CreatedAt, &room.UnreadCount)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *RoomStore) GetMemberIds(ctx context.Context, roomID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
	SELECT user_id FROM room_members WHERE room_id = $1
	`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	IDs := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		IDs = append(IDs, id)
	}
	return IDs, rows.Err()
}
