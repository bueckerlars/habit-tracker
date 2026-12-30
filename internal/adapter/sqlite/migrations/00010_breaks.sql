-- +goose Up
-- A break of one person. habit_id NULL = all their habits. end_on is exclusive; NULL = until they end it.
CREATE TABLE breaks (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id INTEGER REFERENCES habits(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT
);

CREATE INDEX breaks_user ON breaks(user_id);
CREATE INDEX breaks_habit ON breaks(habit_id);

-- +goose Down
DROP TABLE breaks;
