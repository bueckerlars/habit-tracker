-- +goose Up
-- A goal of a group about one of its habits, for a period that includes both days.
CREATE TABLE challenges (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id  INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    kind      TEXT NOT NULL CHECK (kind IN ('together', 'everyone')),
    name      TEXT NOT NULL, -- empty = that of the habit
    first_day TEXT NOT NULL,
    last_day  TEXT NOT NULL,
    target    INTEGER NOT NULL -- together: the sum of all counts, everyone: days per person
);

CREATE INDEX challenges_habit ON challenges(habit_id);

-- +goose Down
DROP TABLE challenges;
