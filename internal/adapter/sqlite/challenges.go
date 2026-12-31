package sqlite

import "habit-tracker/internal/domain"

const selectChallenge = `SELECT c.id, c.habit_id, c.kind, c.name, c.first_day, c.last_day, c.target
	FROM challenges c JOIN habits h ON h.id = c.habit_id WHERE h.group_id = ? `

func challengeFields(c *domain.Challenge) []any {
	return []any{&c.ID, &c.HabitID, &c.Kind, &c.Name, &c.From, &c.Until, &c.Target}
}

func (t tx) Challenge(groupID, id int64) (domain.Challenge, error) {
	return get(t, challengeFields, selectChallenge+`AND c.id = ?`, groupID, id)
}

func (t tx) OpenChallenges(groupID int64, today string) ([]domain.Challenge, error) {
	return list(t, challengeFields, selectChallenge+`AND c.last_day >= ?
		ORDER BY max(c.first_day, ?), c.last_day, c.id`, groupID, today, today)
}

func (t tx) EndedChallenges(groupID int64, today string, limit int) ([]domain.Challenge, error) {
	return list(t, challengeFields, selectChallenge+`AND c.last_day < ? ORDER BY c.last_day DESC, c.id DESC LIMIT ?`, groupID, today, limit)
}

func (t tx) AddChallenge(c domain.Challenge) error {
	return t.exec(`INSERT INTO challenges (habit_id, kind, name, first_day, last_day, target) VALUES (?, ?, ?, ?, ?, ?)`,
		c.HabitID, c.Kind, c.Name, c.From, c.Until, c.Target)
}

func (t tx) UpdateChallenge(c domain.Challenge) error {
	return t.exec(`UPDATE challenges SET habit_id = ?, kind = ?, name = ?, first_day = ?, last_day = ?, target = ? WHERE id = ?`,
		c.HabitID, c.Kind, c.Name, c.From, c.Until, c.Target, c.ID)
}

func (t tx) DeleteChallenge(id int64) error { return t.exec(`DELETE FROM challenges WHERE id = ?`, id) }

// EntrySums starts with the people, because the index on entries only finds days for a known person.
func (t tx) EntrySums(habitID string, from, until string, target int) ([]domain.EntrySum, error) {
	return list(t, func(s *domain.EntrySum) []any { return []any{&s.UserID, &s.Count, &s.Done} },
		`SELECT m.user_id, sum(e.count), count(*) FILTER (WHERE e.count >= ?)
		FROM habit_members m CROSS JOIN entries e ON e.habit_id = m.habit_id AND e.user_id = m.user_id AND e.day BETWEEN ? AND ?
		WHERE m.habit_id = ? GROUP BY m.user_id`, target, from, until, habitID)
}
