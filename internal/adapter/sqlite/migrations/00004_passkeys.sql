-- +goose Up
CREATE TABLE passkeys (
    id            INTEGER PRIMARY KEY,
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    credential_id BLOB NOT NULL UNIQUE,
    credential    BLOB NOT NULL, -- JSON of the webauthn adapter
    created_at    INTEGER NOT NULL
);

CREATE INDEX passkeys_user ON passkeys(user_id);

-- +goose Down
DROP TABLE passkeys;
