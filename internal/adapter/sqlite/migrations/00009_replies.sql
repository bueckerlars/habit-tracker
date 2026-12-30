-- +goose Up
-- A thread has one level: parent_id is always its first comment, reply_to is who got the answer.
ALTER TABLE comments ADD COLUMN parent_id INTEGER REFERENCES comments(id) ON DELETE CASCADE;
ALTER TABLE comments ADD COLUMN reply_to INTEGER REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX comments_parent ON comments(parent_id);
CREATE INDEX comments_reply_to ON comments(reply_to);

CREATE TABLE comment_likes (
    comment_id INTEGER NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- who likes it
    created_at INTEGER NOT NULL, -- in milliseconds
    PRIMARY KEY (comment_id, user_id)
);

CREATE INDEX comment_likes_user ON comment_likes(user_id);

-- +goose Down
DROP TABLE comment_likes;
DROP INDEX comments_reply_to;
DROP INDEX comments_parent;
ALTER TABLE comments DROP COLUMN reply_to;
ALTER TABLE comments DROP COLUMN parent_id;
