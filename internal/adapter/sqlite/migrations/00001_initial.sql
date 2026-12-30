-- +goose Up
CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT NOT NULL,
    is_admin      INTEGER NOT NULL DEFAULT 0,
    token_version INTEGER NOT NULL DEFAULT 1,
    created_at    TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Invite and reset tokens are stored as SHA-256 hashes.
CREATE TABLE invites (
    id         INTEGER PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at INTEGER NOT NULL
);

CREATE TABLE password_resets (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
);

CREATE TABLE groups (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    owner_id   INTEGER NOT NULL REFERENCES users(id),
    join_token TEXT NOT NULL UNIQUE
);

CREATE TABLE group_members (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE (group_id, user_id)
);

-- group_id NULL = personal habit, owned by its single row in habit_members.
CREATE TABLE habits (
    id          INTEGER PRIMARY KEY,
    group_id    INTEGER REFERENCES groups(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    emoji       TEXT NOT NULL,
    color       TEXT NOT NULL,
    archived    INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE habit_members (
    habit_id  INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_on TEXT NOT NULL,
    position  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (habit_id, user_id)
);

-- The rule in force on a day is the latest one with effective_from <= day.
CREATE TABLE habit_rules (
    habit_id       INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    effective_from TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('daily', 'weekdays', 'weekly')),
    weekdays       INTEGER NOT NULL,
    times          INTEGER NOT NULL,
    target         INTEGER NOT NULL,
    PRIMARY KEY (habit_id, effective_from)
);

-- end_on is exclusive; NULL while the habit is archived.
CREATE TABLE habit_pauses (
    habit_id INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT,
    PRIMARY KEY (habit_id, start_on)
);

CREATE TABLE habit_shares (
    habit_id INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    PRIMARY KEY (habit_id, group_id)
);

CREATE TABLE entries (
    habit_id INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    count    INTEGER NOT NULL CHECK (count > 0),
    PRIMARY KEY (habit_id, user_id, day)
);

CREATE INDEX habits_group ON habits(group_id);
CREATE INDEX habit_members_user ON habit_members(user_id);
CREATE INDEX group_members_user ON group_members(user_id);

-- +goose Down
DROP TABLE entries;
DROP TABLE habit_shares;
DROP TABLE habit_pauses;
DROP TABLE habit_rules;
DROP TABLE habit_members;
DROP TABLE habits;
DROP TABLE group_members;
DROP TABLE groups;
DROP TABLE password_resets;
DROP TABLE invites;
DROP TABLE users;
DROP TABLE settings;
