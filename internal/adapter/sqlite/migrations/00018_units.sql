-- +goose Up
-- What is counted, such as ml, and how much one tap adds.
ALTER TABLE habits ADD COLUMN unit TEXT NOT NULL DEFAULT '';
ALTER TABLE habits ADD COLUMN step INTEGER NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE habits DROP COLUMN step;
ALTER TABLE habits DROP COLUMN unit;
