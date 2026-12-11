ALTER TABLE room_members
ADD COLUMN last_read_message_id BIGINT NOT NULL DEFAULT 0;