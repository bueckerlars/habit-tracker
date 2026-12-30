-- +goose Up
-- Whether the guided start is over. Accounts from before it never see it.
ALTER TABLE users ADD COLUMN welcomed INTEGER NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE users DROP COLUMN welcomed;
