-- +goose Up
-- Sessions to list as devices. This table does not decide who is logged in: that is up to
-- the signed token, users.token_version and revoked_sessions.
CREATE TABLE sessions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so an outdated list cannot log out a newer device
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_id   TEXT NOT NULL UNIQUE,
    user_agent TEXT NOT NULL,
    last_used  INTEGER NOT NULL, -- to the hour
    expires_at INTEGER NOT NULL
);

CREATE INDEX sessions_user ON sessions(user_id);

-- +goose Down
DROP TABLE sessions;
