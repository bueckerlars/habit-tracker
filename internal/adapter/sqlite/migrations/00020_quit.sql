-- +goose Up
-- SQLite cannot change a CHECK, so the table is built again with one more kind. Nothing refers to it.
CREATE TABLE habit_rules_new (
    habit_id       INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    effective_from TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('daily', 'weekdays', 'weekly', 'quit')),
    weekdays       INTEGER NOT NULL,
    times          INTEGER NOT NULL,
    target         INTEGER NOT NULL,
    PRIMARY KEY (habit_id, effective_from)
);
INSERT INTO habit_rules_new SELECT habit_id, effective_from, kind, weekdays, times, target FROM habit_rules;
DROP TABLE habit_rules;
ALTER TABLE habit_rules_new RENAME TO habit_rules;

-- +goose Down
-- Habits to quit become daily ones: their relapses then look like completed days, but nothing is deleted.
CREATE TABLE habit_rules_old (
    habit_id       INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    effective_from TEXT NOT NULL,
    kind           TEXT NOT NULL CHECK (kind IN ('daily', 'weekdays', 'weekly')),
    weekdays       INTEGER NOT NULL,
    times          INTEGER NOT NULL,
    target         INTEGER NOT NULL,
    PRIMARY KEY (habit_id, effective_from)
);
INSERT INTO habit_rules_old
    SELECT habit_id, effective_from, CASE kind WHEN 'quit' THEN 'daily' ELSE kind END, weekdays, times, target FROM habit_rules;
DROP TABLE habit_rules;
ALTER TABLE habit_rules_old RENAME TO habit_rules;
