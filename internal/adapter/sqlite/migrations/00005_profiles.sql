-- +goose Up
-- avatar identifies the current picture and is empty without one. The picture
-- has its own table, so that loading users does not read it.
ALTER TABLE users ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN avatar TEXT NOT NULL DEFAULT '';

CREATE TABLE avatars (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    image   BLOB NOT NULL
);

-- +goose Down
DROP TABLE avatars;
ALTER TABLE users DROP COLUMN avatar;
ALTER TABLE users DROP COLUMN description;
