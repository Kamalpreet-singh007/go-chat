package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Kamalpreet-singh007/go-chat/internals/domain"
)

type MessageStore struct {
	db *sql.DB
}

func NewMessageStore(db *sql.DB) *MessageStore {
	return &MessageStore{db: db}
}

func (c *MessageStore) SendMessageToRoom(ctx context.Context, message domain.Message) (domain.Message, error) {
	row := c.db.QueryRowContext(ctx, `
		insert into messages (room_id, sender_id, body)
		select $1::bigint, $2::bigint, $3::text
		where exists (select 1 from room_members where room_id = $1 and user_id = $2)
		returning id, created_at`,
		message.RoomID, message.SenderID, message.Body)

	err := row.Scan(&message.ID, &message.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Message{}, domain.ErrNotMember
		}
		return domain.Message{}, err
	}
	return message, nil
}

func (c *MessageStore) GetRoomHistory(ctx context.Context, roomID, userID, beforeID, limit int64) ([]domain.Message, error) {
	rows, err := c.db.QueryContext(ctx, `
		select id, room_id, sender_id, body, created_at
		from messages m
		where m.room_id = $1
		  and exists (select 1 from room_members where room_id = $1 and user_id = $2)
		  and m.id < $3
		order by m.id desc
		limit $4`,
		roomID, userID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := []domain.Message{}
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return msgs, nil
}

func (c *MessageStore) CountUnread(ctx context.Context, roomID, userID int64) (int64, error) {
	var n int64
	err := c.db.QueryRowContext(ctx, `
		select count(m.id)
		from room_members rm
		left join messages m
		  on m.room_id = rm.room_id and m.id > rm.last_read_message_id
		where rm.room_id = $1 and rm.user_id = $2`,
		roomID, userID).Scan(&n)
	return n, err
}

func (c *MessageStore) MarkRead(ctx context.Context, roomID, userID, upToID int64) error {
	res, err := c.db.ExecContext(ctx, `
		update room_members
		set last_read_message_id = greatest(last_read_message_id, $3)
		where room_id = $1 and user_id = $2`,
		roomID, userID, upToID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotMember
	}
	return nil
}
