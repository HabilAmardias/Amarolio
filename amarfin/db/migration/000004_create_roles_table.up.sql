CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE NOT NULL UNIQUE,
    description TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
);

INSERT INTO roles (name, description)
VALUES
('user', 'default role with default privilege'),
('admin', 'platform admin')
ON CONFLICT(name) DO NOTHING;
