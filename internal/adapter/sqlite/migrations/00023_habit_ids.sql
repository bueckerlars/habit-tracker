-- +goose Up
-- Habit ids become UUIDs, so addresses cannot be guessed and the database uses the same id.
PRAGMA defer_foreign_keys = ON;

CREATE TABLE habit_id_map (
    old_id INTEGER PRIMARY KEY,
    new_id TEXT NOT NULL UNIQUE
);
INSERT INTO habit_id_map (old_id, new_id)
SELECT id, lower(
    hex(randomblob(4)) || '-' ||
    hex(randomblob(2)) || '-' ||
    '4' || substr(hex(randomblob(2)), 2, 3) || '-' ||
    substr('89ab', abs(random()) % 4 + 1, 1) || substr(hex(randomblob(2)), 2, 3) || '-' ||
    hex(randomblob(6))
) FROM habits;

CREATE TABLE habits_new (
    id          TEXT PRIMARY KEY,
    group_id    INTEGER REFERENCES groups(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    emoji       TEXT NOT NULL,
    color       TEXT NOT NULL,
    archived    INTEGER NOT NULL DEFAULT 0,
    origin_id   TEXT REFERENCES habits_new(id) ON DELETE SET NULL,
    unit        TEXT NOT NULL DEFAULT '',
    step        INTEGER NOT NULL DEFAULT 1
);
INSERT INTO habits_new
SELECT m.new_id, h.group_id, h.name, h.description, h.emoji, h.color, h.archived,
       (SELECT new_id FROM habit_id_map WHERE old_id = h.origin_id),
       h.unit, h.step
FROM habits h JOIN habit_id_map m ON m.old_id = h.id;

CREATE TABLE habit_members_new (
    habit_id    TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_on   TEXT NOT NULL,
    position    INTEGER NOT NULL DEFAULT 0,
    time_of_day TEXT NOT NULL DEFAULT '',
    category    TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (habit_id, user_id)
);
INSERT INTO habit_members_new
SELECT m.new_id, user_id, joined_on, position, time_of_day, category
FROM habit_members JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE habit_rules_new (
    habit_id       TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    effective_from TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('daily', 'weekdays', 'weekly', 'quit')),
    weekdays       INTEGER NOT NULL,
    times          INTEGER NOT NULL,
    target         INTEGER NOT NULL,
    PRIMARY KEY (habit_id, effective_from)
);
INSERT INTO habit_rules_new
SELECT m.new_id, effective_from, kind, weekdays, times, target
FROM habit_rules JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE habit_pauses_new (
    habit_id TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT,
    PRIMARY KEY (habit_id, start_on)
);
INSERT INTO habit_pauses_new
SELECT m.new_id, start_on, end_on
FROM habit_pauses JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE habit_shares_new (
    habit_id TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    PRIMARY KEY (habit_id, group_id)
);
INSERT INTO habit_shares_new
SELECT m.new_id, group_id
FROM habit_shares JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE entries_new (
    habit_id TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    count    INTEGER NOT NULL CHECK (count > 0),
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO entries_new
SELECT m.new_id, user_id, day, count
FROM entries JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE breaks_new (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id TEXT REFERENCES habits_new(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT
);
INSERT INTO breaks_new (id, user_id, habit_id, start_on, end_on)
SELECT b.id, b.user_id, m.new_id, b.start_on, b.end_on
FROM breaks b LEFT JOIN habit_id_map m ON m.old_id = b.habit_id;

CREATE TABLE notes_new (
    habit_id TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    text     TEXT NOT NULL,
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO notes_new
SELECT m.new_id, user_id, day, text
FROM notes JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE reminders_new (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id   TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    time       TEXT NOT NULL,
    handled_on TEXT NOT NULL,
    PRIMARY KEY (user_id, habit_id)
);
INSERT INTO reminders_new
SELECT user_id, m.new_id, time, handled_on
FROM reminders JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE entry_changes_new (
    habit_id   TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day        TEXT NOT NULL,
    changed_at INTEGER NOT NULL,
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO entry_changes_new
SELECT m.new_id, user_id, day, changed_at
FROM entry_changes JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE challenges_new (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id  TEXT NOT NULL REFERENCES habits_new(id) ON DELETE CASCADE,
    kind      TEXT NOT NULL CHECK (kind IN ('together', 'everyone')),
    name      TEXT NOT NULL,
    first_day TEXT NOT NULL,
    last_day  TEXT NOT NULL,
    target    INTEGER NOT NULL
);
INSERT INTO challenges_new (id, habit_id, kind, name, first_day, last_day, target)
SELECT c.id, m.new_id, c.kind, c.name, c.first_day, c.last_day, c.target
FROM challenges c JOIN habit_id_map m ON m.old_id = c.habit_id;

CREATE TABLE reactions_new (
    habit_id   TEXT NOT NULL,
    owner_id   INTEGER NOT NULL,
    day        TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    emoji      TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (habit_id, owner_id, day, user_id, emoji),
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries_new(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO reactions_new
SELECT m.new_id, owner_id, day, user_id, emoji, created_at
FROM reactions JOIN habit_id_map m ON m.old_id = habit_id;

CREATE TABLE comments_new (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   TEXT NOT NULL,
    owner_id   INTEGER NOT NULL,
    day        TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    parent_id  INTEGER REFERENCES comments_new(id) ON DELETE CASCADE,
    reply_to   INTEGER REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries_new(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO comments_new (id, habit_id, owner_id, day, user_id, text, created_at, parent_id, reply_to)
SELECT c.id, m.new_id, c.owner_id, c.day, c.user_id, c.text, c.created_at, c.parent_id, c.reply_to
FROM comments c JOIN habit_id_map m ON m.old_id = c.habit_id;

CREATE TABLE comment_likes_new (
    comment_id INTEGER NOT NULL REFERENCES comments_new(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (comment_id, user_id)
);
INSERT INTO comment_likes_new SELECT comment_id, user_id, created_at FROM comment_likes;

CREATE TABLE photos_new (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   TEXT NOT NULL,
    user_id    INTEGER NOT NULL,
    day        TEXT NOT NULL,
    version    TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    image      BLOB NOT NULL,
    UNIQUE (habit_id, user_id, day),
    FOREIGN KEY (habit_id, user_id, day) REFERENCES entries_new(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO photos_new (id, habit_id, user_id, day, version, created_at, image)
SELECT p.id, m.new_id, p.user_id, p.day, p.version, p.created_at, p.image
FROM photos p JOIN habit_id_map m ON m.old_id = p.habit_id;

DROP TABLE comment_likes;
DROP TABLE comments;
DROP TABLE reactions;
DROP TABLE photos;
DROP TABLE challenges;
DROP TABLE entry_changes;
DROP TABLE reminders;
DROP TABLE notes;
DROP TABLE breaks;
DROP TABLE entries;
DROP TABLE habit_shares;
DROP TABLE habit_pauses;
DROP TABLE habit_rules;
DROP TABLE habit_members;
DROP TABLE habits;
DROP TABLE habit_id_map;

ALTER TABLE habits_new RENAME TO habits;
ALTER TABLE habit_members_new RENAME TO habit_members;
ALTER TABLE habit_rules_new RENAME TO habit_rules;
ALTER TABLE habit_pauses_new RENAME TO habit_pauses;
ALTER TABLE habit_shares_new RENAME TO habit_shares;
ALTER TABLE entries_new RENAME TO entries;
ALTER TABLE breaks_new RENAME TO breaks;
ALTER TABLE notes_new RENAME TO notes;
ALTER TABLE reminders_new RENAME TO reminders;
ALTER TABLE entry_changes_new RENAME TO entry_changes;
ALTER TABLE challenges_new RENAME TO challenges;
ALTER TABLE reactions_new RENAME TO reactions;
ALTER TABLE comments_new RENAME TO comments;
ALTER TABLE comment_likes_new RENAME TO comment_likes;
ALTER TABLE photos_new RENAME TO photos;

CREATE INDEX habits_group ON habits(group_id);
CREATE INDEX habit_members_user ON habit_members(user_id);
CREATE INDEX breaks_user ON breaks(user_id);
CREATE INDEX breaks_habit ON breaks(habit_id);
CREATE INDEX challenges_habit ON challenges(habit_id);
CREATE INDEX comments_entry ON comments(habit_id, owner_id, day);
CREATE INDEX comments_user ON comments(user_id);
CREATE INDEX comments_owner ON comments(owner_id);
CREATE INDEX comments_parent ON comments(parent_id);
CREATE INDEX comments_reply_to ON comments(reply_to);
CREATE INDEX comment_likes_user ON comment_likes(user_id);
CREATE INDEX entry_changes_time ON entry_changes(changed_at);
CREATE INDEX photos_user ON photos(user_id);
CREATE INDEX reactions_user ON reactions(user_id);
CREATE INDEX reactions_owner ON reactions(owner_id);
CREATE INDEX reminders_habit ON reminders(habit_id);
CREATE INDEX reminders_time ON reminders(time);

-- +goose Down
PRAGMA defer_foreign_keys = ON;

CREATE TABLE habit_id_map (
    new_id TEXT PRIMARY KEY,
    old_id INTEGER NOT NULL UNIQUE
);
INSERT INTO habit_id_map (new_id, old_id)
SELECT id, row_number() OVER (ORDER BY rowid) FROM habits;

CREATE TABLE habits_old (
    id          INTEGER PRIMARY KEY,
    group_id    INTEGER REFERENCES groups(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    emoji       TEXT NOT NULL,
    color       TEXT NOT NULL,
    archived    INTEGER NOT NULL DEFAULT 0,
    origin_id   INTEGER REFERENCES habits_old(id) ON DELETE SET NULL,
    unit        TEXT NOT NULL DEFAULT '',
    step        INTEGER NOT NULL DEFAULT 1
);
INSERT INTO habits_old
SELECT m.old_id, h.group_id, h.name, h.description, h.emoji, h.color, h.archived,
       (SELECT old_id FROM habit_id_map WHERE new_id = h.origin_id),
       h.unit, h.step
FROM habits h JOIN habit_id_map m ON m.new_id = h.id;

CREATE TABLE habit_members_old (
    habit_id    INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_on   TEXT NOT NULL,
    position    INTEGER NOT NULL DEFAULT 0,
    time_of_day TEXT NOT NULL DEFAULT '',
    category    TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (habit_id, user_id)
);
INSERT INTO habit_members_old
SELECT m.old_id, user_id, joined_on, position, time_of_day, category
FROM habit_members JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE habit_rules_old (
    habit_id       INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    effective_from TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('daily', 'weekdays', 'weekly', 'quit')),
    weekdays       INTEGER NOT NULL,
    times          INTEGER NOT NULL,
    target         INTEGER NOT NULL,
    PRIMARY KEY (habit_id, effective_from)
);
INSERT INTO habit_rules_old
SELECT m.old_id, effective_from, kind, weekdays, times, target
FROM habit_rules JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE habit_pauses_old (
    habit_id INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT,
    PRIMARY KEY (habit_id, start_on)
);
INSERT INTO habit_pauses_old
SELECT m.old_id, start_on, end_on
FROM habit_pauses JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE habit_shares_old (
    habit_id INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    PRIMARY KEY (habit_id, group_id)
);
INSERT INTO habit_shares_old
SELECT m.old_id, group_id
FROM habit_shares JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE entries_old (
    habit_id INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    count    INTEGER NOT NULL CHECK (count > 0),
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO entries_old
SELECT m.old_id, user_id, day, count
FROM entries JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE breaks_old (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id INTEGER REFERENCES habits_old(id) ON DELETE CASCADE,
    start_on TEXT NOT NULL,
    end_on   TEXT
);
INSERT INTO breaks_old (id, user_id, habit_id, start_on, end_on)
SELECT b.id, b.user_id, m.old_id, b.start_on, b.end_on
FROM breaks b LEFT JOIN habit_id_map m ON m.new_id = b.habit_id;

CREATE TABLE notes_old (
    habit_id INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT NOT NULL,
    text     TEXT NOT NULL,
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO notes_old
SELECT m.old_id, user_id, day, text
FROM notes JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE reminders_old (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    habit_id   INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    time       TEXT NOT NULL,
    handled_on TEXT NOT NULL,
    PRIMARY KEY (user_id, habit_id)
);
INSERT INTO reminders_old
SELECT user_id, m.old_id, time, handled_on
FROM reminders JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE entry_changes_old (
    habit_id   INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day        TEXT NOT NULL,
    changed_at INTEGER NOT NULL,
    PRIMARY KEY (habit_id, user_id, day)
);
INSERT INTO entry_changes_old
SELECT m.old_id, user_id, day, changed_at
FROM entry_changes JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE challenges_old (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id  INTEGER NOT NULL REFERENCES habits_old(id) ON DELETE CASCADE,
    kind      TEXT NOT NULL CHECK (kind IN ('together', 'everyone')),
    name      TEXT NOT NULL,
    first_day TEXT NOT NULL,
    last_day  TEXT NOT NULL,
    target    INTEGER NOT NULL
);
INSERT INTO challenges_old (id, habit_id, kind, name, first_day, last_day, target)
SELECT c.id, m.old_id, c.kind, c.name, c.first_day, c.last_day, c.target
FROM challenges c JOIN habit_id_map m ON m.new_id = c.habit_id;

CREATE TABLE reactions_old (
    habit_id   INTEGER NOT NULL,
    owner_id   INTEGER NOT NULL,
    day        TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    emoji      TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (habit_id, owner_id, day, user_id, emoji),
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries_old(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO reactions_old
SELECT m.old_id, owner_id, day, user_id, emoji, created_at
FROM reactions JOIN habit_id_map m ON m.new_id = habit_id;

CREATE TABLE comments_old (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   INTEGER NOT NULL,
    owner_id   INTEGER NOT NULL,
    day        TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    parent_id  INTEGER REFERENCES comments_old(id) ON DELETE CASCADE,
    reply_to   INTEGER REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (habit_id, owner_id, day) REFERENCES entries_old(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO comments_old (id, habit_id, owner_id, day, user_id, text, created_at, parent_id, reply_to)
SELECT c.id, m.old_id, c.owner_id, c.day, c.user_id, c.text, c.created_at, c.parent_id, c.reply_to
FROM comments c JOIN habit_id_map m ON m.new_id = c.habit_id;

CREATE TABLE comment_likes_old (
    comment_id INTEGER NOT NULL REFERENCES comments_old(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (comment_id, user_id)
);
INSERT INTO comment_likes_old SELECT comment_id, user_id, created_at FROM comment_likes;

CREATE TABLE photos_old (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    day        TEXT NOT NULL,
    version    TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    image      BLOB NOT NULL,
    UNIQUE (habit_id, user_id, day),
    FOREIGN KEY (habit_id, user_id, day) REFERENCES entries_old(habit_id, user_id, day) ON DELETE CASCADE ON UPDATE CASCADE
);
INSERT INTO photos_old (id, habit_id, user_id, day, version, created_at, image)
SELECT p.id, m.old_id, p.user_id, p.day, p.version, p.created_at, p.image
FROM photos p JOIN habit_id_map m ON m.new_id = p.habit_id;

DROP TABLE comment_likes;
DROP TABLE comments;
DROP TABLE reactions;
DROP TABLE photos;
DROP TABLE challenges;
DROP TABLE entry_changes;
DROP TABLE reminders;
DROP TABLE notes;
DROP TABLE breaks;
DROP TABLE entries;
DROP TABLE habit_shares;
DROP TABLE habit_pauses;
DROP TABLE habit_rules;
DROP TABLE habit_members;
DROP TABLE habits;
DROP TABLE habit_id_map;

ALTER TABLE habits_old RENAME TO habits;
ALTER TABLE habit_members_old RENAME TO habit_members;
ALTER TABLE habit_rules_old RENAME TO habit_rules;
ALTER TABLE habit_pauses_old RENAME TO habit_pauses;
ALTER TABLE habit_shares_old RENAME TO habit_shares;
ALTER TABLE entries_old RENAME TO entries;
ALTER TABLE breaks_old RENAME TO breaks;
ALTER TABLE notes_old RENAME TO notes;
ALTER TABLE reminders_old RENAME TO reminders;
ALTER TABLE entry_changes_old RENAME TO entry_changes;
ALTER TABLE challenges_old RENAME TO challenges;
ALTER TABLE reactions_old RENAME TO reactions;
ALTER TABLE comments_old RENAME TO comments;
ALTER TABLE comment_likes_old RENAME TO comment_likes;
ALTER TABLE photos_old RENAME TO photos;

CREATE INDEX habits_group ON habits(group_id);
CREATE INDEX habit_members_user ON habit_members(user_id);
CREATE INDEX breaks_user ON breaks(user_id);
CREATE INDEX breaks_habit ON breaks(habit_id);
CREATE INDEX challenges_habit ON challenges(habit_id);
CREATE INDEX comments_entry ON comments(habit_id, owner_id, day);
CREATE INDEX comments_user ON comments(user_id);
CREATE INDEX comments_owner ON comments(owner_id);
CREATE INDEX comments_parent ON comments(parent_id);
CREATE INDEX comments_reply_to ON comments(reply_to);
CREATE INDEX comment_likes_user ON comment_likes(user_id);
CREATE INDEX entry_changes_time ON entry_changes(changed_at);
CREATE INDEX photos_user ON photos(user_id);
CREATE INDEX reactions_user ON reactions(user_id);
CREATE INDEX reactions_owner ON reactions(owner_id);
CREATE INDEX reminders_habit ON reminders(habit_id);
CREATE INDEX reminders_time ON reminders(time);
