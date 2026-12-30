-- +goose Up
-- A private note about a day. It needs no entry, so it refers to the habit and not to entries.
CREATE TABLE notes (
    habit_id INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    text     TEXT NOT NULL,
    PRIMARY KEY (habit_id, user_id, day)
);

-- +goose Down
DROP TABLE notes;
