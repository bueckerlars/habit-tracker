-- +goose Up
-- Reactions belong to an entry: they move and disappear with it.
CREATE TABLE reactions (
    habit_id INTEGER NOT NULL,
    owner_id INTEGER NOT NULL, -- whose entry it is
    day      TEXT NOT NULL,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- who reacted
    emoji    TEXT NOT NULL,
    PRIMARY KEY (habit_id, owner_id, day, user_id, emoji),
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX reactions_user ON reactions(user_id);

-- +goose Down
DROP TABLE reactions;
