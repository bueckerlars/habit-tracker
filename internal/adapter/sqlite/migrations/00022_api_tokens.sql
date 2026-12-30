-- +goose Up
CREATE TABLE api_tokens (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so an outdated list cannot revoke a newer token
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    can_log    INTEGER NOT NULL, -- otherwise it only reads
    token_hash TEXT NOT NULL UNIQUE, -- SHA-256
    created_at INTEGER NOT NULL,
    last_used  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX api_tokens_user ON api_tokens(user_id);

-- +goose Down
DROP TABLE api_tokens;
