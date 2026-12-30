-- +goose Up
-- Times are in milliseconds, so that nothing gets lost between two events in the same second.
ALTER TABLE reactions ADD COLUMN created_at INTEGER NOT NULL DEFAULT 0;
UPDATE reactions SET created_at = CAST(strftime('%s', 'now') AS INTEGER) * 1000;
ALTER TABLE users ADD COLUMN news_seen_at INTEGER NOT NULL DEFAULT 0;
-- Reactions from before the update are not news.
UPDATE users SET news_seen_at = coalesce((SELECT max(created_at) FROM reactions), 0);

CREATE INDEX photos_user ON photos(user_id);
CREATE INDEX reactions_owner ON reactions(owner_id);
CREATE INDEX comments_owner ON comments(owner_id);

-- +goose Down
DROP INDEX photos_user;
DROP INDEX comments_owner;
DROP INDEX reactions_owner;
ALTER TABLE users DROP COLUMN news_seen_at;
ALTER TABLE reactions DROP COLUMN created_at;
