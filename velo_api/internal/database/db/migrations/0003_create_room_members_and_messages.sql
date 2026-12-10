-- +goose Up
CREATE TABLE room_members (
    room_id BIGINT NOT NULL REFERENCES chatrooms(chat_id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    role VARCHAR(16) NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    joined_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (room_id, user_id)
);

CREATE INDEX idx_room_members_user ON room_members(user_id);

CREATE TABLE messages (
    message_id BIGINT PRIMARY KEY,
    room_id BIGINT NOT NULL REFERENCES chatrooms(chat_id) ON DELETE CASCADE,
    sender_id BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    content TEXT NOT NULL CHECK (char_length(content) BETWEEN 1 AND 4000),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_messages_room_created ON messages(room_id, message_id);

-- Backfill: existing room owners become members of their rooms
INSERT INTO room_members (room_id, user_id, role)
SELECT chat_id, room_owner, 'owner' FROM chatrooms
ON CONFLICT (room_id, user_id) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS room_members;
