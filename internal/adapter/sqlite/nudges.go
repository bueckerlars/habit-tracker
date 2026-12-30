package sqlite

import "time"

func (t tx) LastNudge(fromID, toID int64) (string, error) {
	return get(t, column[string], `SELECT coalesce((SELECT day FROM nudges WHERE from_id = ? AND to_id = ?), '')`, fromID, toID)
}

func (t tx) SaveNudge(fromID, toID int64, day string, at time.Time) error {
	return t.exec(`INSERT OR REPLACE INTO nudges (from_id, to_id, day, created_at) VALUES (?, ?, ?, ?)`, fromID, toID, day, at.UnixMilli())
}
