-- +goose Up
-- The group habit that a personal copy was made from when its owner left. It offers the way back.
ALTER TABLE habits ADD COLUMN origin_id INTEGER REFERENCES habits(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE habits DROP COLUMN origin_id;
