-- +goose Up
CREATE TYPE room_type AS ENUM ('private', 'group');
CREATE TYPE room_privacy AS ENUM ('private', 'public');

CREATE TABLE chatrooms (
    chat_id BIGINT PRIMARY KEY,
    room_owner BIGINT NOT NULL,
    room_type room_type NOT NULL DEFAULT 'group',
    room_privacy room_privacy NOT NULL DEFAULT 'private',
    room_name VARCHAR(30),
    room_avatar VARCHAR(255),
    room_desc TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (room_owner) REFERENCES users(user_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE chatrooms;
DROP TYPE IF EXISTS room_privacy;
DROP TYPE IF EXISTS room_type;
