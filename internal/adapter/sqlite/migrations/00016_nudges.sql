-- +goose Up
-- The latest nudge from one person to another. A new one replaces it, so they do not pile up.
CREATE TABLE nudges (
    from_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day        TEXT NOT NULL, -- of the person who nudged
    created_at INTEGER NOT NULL, -- in milliseconds
    PRIMARY KEY (from_id, to_id)
);

CREATE INDEX nudges_to ON nudges(to_id);

ALTER TABLE users ADD COLUMN nudges_off INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE users DROP COLUMN nudges_off;
DROP TABLE nudges;
