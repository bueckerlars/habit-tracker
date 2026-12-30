-- +goose Up
-- When entries were last changed, also those that were removed, so that a change made
-- offline does not undo a newer one. Rows are deleted once no change that old is accepted.
CREATE TABLE entry_changes (
    habit_id   INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day        TEXT NOT NULL,
    changed_at INTEGER NOT NULL, -- milliseconds
    PRIMARY KEY (habit_id, user_id, day)
);

CREATE INDEX entry_changes_time ON entry_changes(changed_at);

-- +goose Down
DROP TABLE entry_changes;
