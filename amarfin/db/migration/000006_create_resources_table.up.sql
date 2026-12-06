CREATE TABLE IF NOT EXISTS resources (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
);

INSERT INTO resources (name)
VALUES
('transactions'),
('transaction_categories'),
('transaction_schedulers'),
('roles'),
('privileges'),
('rbac'),
('users')
ON CONFLICT(name) DO NOTHING;
