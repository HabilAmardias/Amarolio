CREATE TABLE IF NOT EXISTS transaction_categories (
    id TEXT PRIMARY KEY NOT NULL DEFAULT (
            lower(hex(randomblob(4))) || '-' ||
            lower(hex(randomblob(2))) || '-4' ||
            substr(lower(hex(randomblob(2))), 2) || '-' ||
            substr('89ab', abs(random()) % 4 + 1, 1) ||
            substr(lower(hex(randomblob(2))), 2) || '-' ||
            lower(hex(randomblob(6)))
        ),
    category_name TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
);

INSERT INTO transaction_categories (category_name)
VALUES
('food'),
('travel'),
('invest'),
('wage'),
('entertainment'),
('hobby'),
('shopping'),
('freelance')
ON CONFLICT(category_name) DO NOTHING;
