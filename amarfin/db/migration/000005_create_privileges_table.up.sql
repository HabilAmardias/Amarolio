CREATE TABLE IF NOT EXISTS privileges (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

INSERT INTO privileges (name, description)
VALUES
('create', 'create new resource'),
('deleteOwn', 'delete resource of their own'),
('deleteAll', 'delete all resource'),
('updateOwn', 'update resource of their own'),
('updateAll', 'update all resource'),
('readOwn', 'read their own resource'),
('readAll', 'read all resource')
ON CONFLICT(name) DO NOTHING;
