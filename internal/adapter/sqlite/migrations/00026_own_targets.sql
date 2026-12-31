-- +goose Up
-- What a participant of a group habit set for themselves: every change of the target as a JSON array, oldest
-- first and with 0 for the one of the group, and the amounts, where the step 0 stands for those of the group.
ALTER TABLE habit_members ADD COLUMN targets TEXT NOT NULL DEFAULT '[]';
ALTER TABLE habit_members ADD COLUMN step INTEGER NOT NULL DEFAULT 0;
ALTER TABLE habit_members ADD COLUMN amounts TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE habit_members DROP COLUMN amounts;
ALTER TABLE habit_members DROP COLUMN step;
ALTER TABLE habit_members DROP COLUMN targets;
