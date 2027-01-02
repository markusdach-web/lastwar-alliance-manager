-- +goose Up

-- Access keys for the VS and donation import alone (import_keys.go). Only the SHA-256 of a
-- key is kept. A key acts for the administrator who created it and dies with the account.
CREATE TABLE IF NOT EXISTS import_keys (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL,
    key_hash     TEXT NOT NULL UNIQUE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS import_keys;
