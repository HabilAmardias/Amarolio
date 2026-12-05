CREATE TABLE IF NOT EXISTS resources (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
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
