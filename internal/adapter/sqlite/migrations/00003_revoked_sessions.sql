-- +goose Up
-- Sessions that were logged out before they expired.
CREATE TABLE revoked_sessions (
    id         TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE revoked_sessions;
