-- +goose Up
-- Further amounts to choose from besides the step, as a JSON array.
ALTER TABLE habits ADD COLUMN amounts TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE habits DROP COLUMN amounts;
