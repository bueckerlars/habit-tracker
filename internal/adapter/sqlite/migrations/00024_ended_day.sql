-- +goose Up
-- The last day that someone ended between midnight and 4:00, when it would end by itself.
ALTER TABLE users ADD COLUMN ended_day TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN ended_day;
