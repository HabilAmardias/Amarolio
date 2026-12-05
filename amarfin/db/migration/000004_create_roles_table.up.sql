CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE NOT NULL UNIQUE,
    description TEXT NOT NULL,
    created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

INSERT INTO roles (name, description)
VALUES
('user', 'default role with default privilege'),
('admin', 'platform admin')
ON CONFLICT(name) DO NOTHING;
