
CREATE TABLE IF NOT EXISTS transactions (
    id TEXT PRIMARY KEY NOT NULL,
    amount INTEGER NOT NULL,
    user_id TEXT NOT NULL,
    transaction_category_id TEXT REFERENCES transaction_categories(id),
    description TEXT NOT NULL,

    scheduler_id TEXT,
    scheduled_for TEXT, -- timestamptz

    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER, -- unix

    FOREIGN KEY (scheduler_id)
        REFERENCES transaction_schedulers(id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_scheduler_execution
        UNIQUE (scheduler_id, scheduled_for),
    CONSTRAINT amount_neq_zero CHECK (
        amount != 0
    ),
    CONSTRAINT chk_scheduler_execution CHECK (
        (scheduler_id IS NULL AND scheduled_for IS NULL)
        OR
        (scheduler_id IS NOT NULL AND scheduled_for IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_transactions_user_id
    ON transactions(user_id);

CREATE INDEX IF NOT EXISTS idx_transactions_scheduler_id
    ON transactions(scheduler_id);
