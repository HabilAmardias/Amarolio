CREATE TABLE IF NOT EXISTS privileges (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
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
