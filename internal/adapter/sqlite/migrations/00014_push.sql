-- +goose Up
-- Where a browser gets push notifications. It ends with the session that switched them on.
CREATE TABLE push_subscriptions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so a late "gone" cannot delete a newer one
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL UNIQUE, -- sessions.token_id, but the session need not be listed there
    expires_at INTEGER NOT NULL,     -- of the session
    endpoint   TEXT NOT NULL UNIQUE,
    public_key BLOB NOT NULL,
    auth       BLOB NOT NULL,
    locale     TEXT NOT NULL
);

CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);

-- handled_on is the last day on which the reminder was sent or not needed.
CREATE TABLE reminders (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id   INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    time       TEXT NOT NULL, -- HH:MM in the time zone of the user
    handled_on TEXT NOT NULL,
    PRIMARY KEY (user_id, habit_id)
);

CREATE INDEX reminders_habit ON reminders(habit_id);
CREATE INDEX reminders_time ON reminders(time);

-- IANA name from the device that was used last, empty until one told it.
ALTER TABLE users ADD COLUMN time_zone TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN time_zone;
DROP TABLE reminders;
DROP TABLE push_subscriptions;
