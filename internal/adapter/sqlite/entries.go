package sqlite

import "habit-tracker/internal/domain"

func (t tx) EntryCount(e domain.EntryID) (int, error) {
	return get(t, column[int], `SELECT count FROM entries WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
}

func (t tx) Reactions(e domain.EntryID) ([]domain.Reaction, error) {
	return list(t, func(r *domain.Reaction) []any { return []any{&r.User.ID, &r.User.Username, &r.Emoji} },
		`SELECT u.id, u.username, r.emoji FROM reactions r JOIN users u ON u.id = r.user_id
		WHERE r.habit_id = ? AND r.owner_id = ? AND r.day = ? ORDER BY r.rowid`, e.HabitID, e.UserID, e.Day)
}

func (t tx) AddReaction(e domain.EntryID, userID int64, emoji string) error {
	return t.exec(`INSERT INTO reactions VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, e.HabitID, e.UserID, e.Day, userID, emoji)
}

func (t tx) RemoveReaction(e domain.EntryID, userID int64, emoji string) error {
	return t.exec(`DELETE FROM reactions WHERE habit_id = ? AND owner_id = ? AND day = ? AND user_id = ? AND emoji = ?`,
		e.HabitID, e.UserID, e.Day, userID, emoji)
}
