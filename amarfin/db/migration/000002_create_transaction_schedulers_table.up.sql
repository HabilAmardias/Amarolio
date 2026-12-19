CREATE TABLE IF NOT EXISTS transaction_schedulers (
    id TEXT PRIMARY KEY NOT NULL,

    frequency TEXT NOT NULL
        CHECK (frequency IN ('monthly', 'daily')),

    date_of_month INTEGER, -- monthly only, 1-28

    timezone TEXT NOT NULL, -- IANA timezone
    local_time TEXT NOT NULL, -- hh:mm:ss

    start_at TEXT NOT NULL, -- yyyy-mm-dd
    end_at TEXT, -- yyyy-mm-dd

    amount INTEGER NOT NULL,
    user_id TEXT NOT NULL,
    transaction_category_id TEXT REFERENCES transaction_categories(id),
    description TEXT NOT NULL,

    next_run_at TEXT NOT NULL, -- yyyy-mm-dd

    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER, -- unix

    CONSTRAINT chk_date_of_month CHECK (
        (frequency = 'monthly' AND date_of_month BETWEEN 1 AND 28)
        OR
        (frequency = 'daily' AND date_of_month IS NULL)
    ),

    CONSTRAINT chk_date_range CHECK (
        end_at IS NULL OR end_at >= start_at
    )
);

CREATE INDEX IF NOT EXISTS idx_transaction_schedulers_user_id
    ON transaction_schedulers(user_id);

CREATE INDEX IF NOT EXISTS idx_transaction_schedulers_next_run_at
    ON transaction_schedulers(next_run_at)
    WHERE deleted_at IS NULL;
