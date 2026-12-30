-- +goose Up
-- How a person sorts a habit into their own list. Nobody else sees it.
ALTER TABLE habit_members ADD COLUMN time_of_day TEXT NOT NULL DEFAULT ''; -- morning, midday, evening or empty
ALTER TABLE habit_members ADD COLUMN category TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE habit_members DROP COLUMN category;
ALTER TABLE habit_members DROP COLUMN time_of_day;
