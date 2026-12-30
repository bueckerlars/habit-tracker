-- +goose Up
-- A photo belongs to an entry: it moves and disappears with it. The image comes
-- last, so that reading the other columns does not load it.
CREATE TABLE photos (
    habit_id   INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    day        TEXT NOT NULL,
    version    TEXT NOT NULL, -- changes with the image
    created_at INTEGER NOT NULL,
    image      BLOB NOT NULL,
    PRIMARY KEY (habit_id, user_id, day),
    FOREIGN KEY (habit_id, user_id, day) REFERENCES entries(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);

-- +goose Down
DROP TABLE photos;
