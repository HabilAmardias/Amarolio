CREATE TABLE IF NOT EXISTS transaction_categories (
    id TEXT PRIMARY NOT NULL,
    category_name TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
