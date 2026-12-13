CREATE TABLE IF NOT EXISTS transaction_categories (
    id TEXT PRIMARY KEY NOT NULL,
    category_name TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
);
