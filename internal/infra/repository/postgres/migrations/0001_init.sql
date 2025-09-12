CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    pass_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rooms (
    id_room SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

INSERT INTO rooms (name)
VALUES ('general') ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS messages (
    id_message SERIAL PRIMARY KEY,
    room_id INT NOT NULL REFERENCES rooms(id_room),
    author_id TEXT NULL REFERENCES users(id),
    author_name TEXT NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_room_created_at
ON messages(room_id, created_at DESC);