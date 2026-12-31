package sqlite

import "habit-tracker/internal/domain"

func (t tx) Breaks(userID int64) ([]domain.Break, error) {
	return list(t, func(b *domain.Break) []any { return []any{&b.ID, &b.HabitID, &b.Start, &b.End} },
		`SELECT id, coalesce(habit_id, ''), start_on, coalesce(end_on, '')
		FROM breaks WHERE user_id = ? ORDER BY start_on DESC, id DESC`, userID)
}

func (t tx) AddBreak(userID int64, b domain.Break) error {
	return t.exec(`INSERT INTO breaks (user_id, habit_id, start_on, end_on) VALUES (?, nullif(?, ''), ?, nullif(?, ''))`,
		userID, b.HabitID, b.Start, b.End)
}

func (t tx) UpdateBreak(b domain.Break) error {
	return t.exec(`UPDATE breaks SET start_on = ?, end_on = nullif(?, '') WHERE id = ?`, b.Start, b.End, b.ID)
}

func (t tx) DeleteBreak(id int64) error { return t.exec(`DELETE FROM breaks WHERE id = ?`, id) }

func (t tx) MoveBreaks(fromHabitID, toHabitID string, userID int64) error {
	return t.exec(`UPDATE breaks SET habit_id = ? WHERE habit_id = ? AND user_id = ?`, toHabitID, fromHabitID, userID)
}

func (t tx) RemoveBreaks(habitID string, userID int64) error {
	return t.exec(`DELETE FROM breaks WHERE habit_id = ? AND user_id = ?`, habitID, userID)
}
