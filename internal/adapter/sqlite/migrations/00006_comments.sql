-- +goose Up
-- Comments belong to an entry: they move and disappear with it.
CREATE TABLE comments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   INTEGER NOT NULL,
    owner_id   INTEGER NOT NULL, -- whose entry it is
    day        TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- who wrote it
    text       TEXT NOT NULL,
    created_at INTEGER NOT NULL, -- in milliseconds
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX comments_entry ON comments(habit_id, owner_id, day);
CREATE INDEX comments_user ON comments(user_id);

-- +goose Down
DROP TABLE comments;
