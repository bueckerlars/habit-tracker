package sqlite

import (
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// selectHabit loads habits with their latest rule and their group, if any.
const selectHabit = `SELECT h.id, h.name, h.description, h.emoji, h.color, h.unit, h.step, h.amounts, h.archived, coalesce(h.origin_id, ''),
		r.effective_from, r.kind, r.weekdays, r.times, r.target,
		g.id, coalesce(g.name, ''), coalesce(g.owner_id, 0)
	FROM habits h
	JOIN habit_rules r ON r.habit_id = h.id
		AND r.effective_from = (SELECT max(effective_from) FROM habit_rules WHERE habit_id = h.id)
	LEFT JOIN groups g ON g.id = h.group_id `

// jsonArray is a list in a single column. It is never null.
type jsonArray[T any] []T

func (a jsonArray[T]) Value() (driver.Value, error) {
	data, err := json.Marshal(append([]T{}, a...))
	return string(data), err
}

func (a *jsonArray[T]) Scan(value any) error {
	text, ok := value.(string)
	if !ok {
		return fmt.Errorf("a list is stored as %T", value)
	}
	return json.Unmarshal([]byte(text), a)
}

type habitRow struct {
	domain.Habit
	groupID sql.NullInt64
	group   domain.HabitGroup
}

func (r *habitRow) fields() []any {
	return append(append([]any{&r.ID, &r.Name, &r.Description, &r.Emoji, &r.Color, &r.Unit, &r.Step, (*jsonArray[int])(&r.Amounts), &r.Archived, &r.OriginID}, ruleFields(&r.Rule)...),
		&r.groupID, &r.group.Name, &r.group.OwnerID)
}

func (r habitRow) habit() domain.Habit {
	if r.groupID.Valid {
		r.group.ID = r.groupID.Int64
		r.Group = &r.group
	}
	return r.Habit
}

func ruleFields(r *streak.Rule) []any {
	return []any{&r.From, &r.Kind, &r.Weekdays, &r.Times, &r.Target}
}

func (t tx) Habit(id string) (domain.Habit, error) {
	row, err := get(t, (*habitRow).fields, selectHabit+`WHERE h.id = ?`, id)
	return row.habit(), err
}

func (t tx) habits(where string, args ...any) ([]domain.Habit, error) {
	rows, err := list(t, (*habitRow).fields, selectHabit+where, args...)
	out := make([]domain.Habit, len(rows))
	for i, r := range rows {
		out[i] = r.habit()
	}
	return out, err
}

func (t tx) HabitsOf(userID int64, archived bool) ([]domain.Habit, error) {
	return t.habits(`JOIN habit_members m ON m.habit_id = h.id
		WHERE m.user_id = ? AND h.archived = ? ORDER BY m.position, h.rowid`, userID, archived)
}

func (t tx) HabitsOfGroup(groupID int64) ([]domain.Habit, error) {
	return t.habits(`WHERE h.group_id = ? ORDER BY h.archived, h.rowid`, groupID)
}

func (t tx) SharedHabits(groupID, userID int64) ([]domain.Habit, error) {
	return t.habits(`JOIN habit_shares s ON s.habit_id = h.id JOIN habit_members m ON m.habit_id = h.id
		WHERE s.group_id = ? AND m.user_id = ? AND NOT h.archived ORDER BY m.position, h.rowid`, groupID, userID)
}

func newHabitID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (t tx) AddHabit(h domain.Habit) (string, error) {
	id := newHabitID()
	var groupID *int64
	if h.Group != nil {
		groupID = &h.Group.ID
	}
	err := t.exec(`INSERT INTO habits (id, group_id, name, description, emoji, color, unit, step, amounts, archived, origin_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, nullif(?, ''))`,
		id, groupID, h.Name, h.Description, h.Emoji, h.Color, h.Unit, h.Step, jsonArray[int](h.Amounts), h.Archived, h.OriginID)
	return id, err
}

func (t tx) UpdateHabit(h domain.Habit) error {
	return t.exec(`UPDATE habits SET name = ?, description = ?, emoji = ?, color = ?, unit = ?, step = ?, amounts = ?, archived = ? WHERE id = ?`,
		h.Name, h.Description, h.Emoji, h.Color, h.Unit, h.Step, jsonArray[int](h.Amounts), h.Archived, h.ID)
}

func (t tx) DeleteHabit(id string) error { return t.exec(`DELETE FROM habits WHERE id = ?`, id) }

func (t tx) DeletePersonalHabits(userID int64) error {
	return t.exec(`DELETE FROM habits WHERE group_id IS NULL AND id IN (SELECT habit_id FROM habit_members WHERE user_id = ?)`, userID)
}

func (t tx) Rules(habitID string) ([]streak.Rule, error) {
	return list(t, ruleFields, `SELECT effective_from, kind, weekdays, times, target FROM habit_rules WHERE habit_id = ? ORDER BY effective_from`, habitID)
}

func (t tx) SetRules(habitID string, rules []streak.Rule) error {
	if err := t.exec(`DELETE FROM habit_rules WHERE habit_id = ?`, habitID); err != nil {
		return err
	}
	for _, r := range rules {
		if err := t.exec(`INSERT INTO habit_rules VALUES (?, ?, ?, ?, ?, ?)`, habitID, r.From, r.Kind, r.Weekdays, r.Times, r.Target); err != nil {
			return err
		}
	}
	return nil
}

func (t tx) Pauses(habitID string) ([]streak.Pause, error) {
	return list(t, func(p *streak.Pause) []any { return []any{&p.Start, &p.End} },
		`SELECT start_on, coalesce(end_on, '') FROM habit_pauses WHERE habit_id = ? ORDER BY start_on`, habitID)
}

func (t tx) SavePause(habitID string, p streak.Pause) error {
	return t.exec(`INSERT OR REPLACE INTO habit_pauses VALUES (?, ?, nullif(?, ''))`, habitID, p.Start, p.End)
}

const selectParticipant = `SELECT user_id, joined_on, position, time_of_day, category, targets, step, amounts FROM habit_members WHERE habit_id = ? `

func participantFields(p *domain.Participant) []any {
	return []any{
		&p.UserID, &p.JoinedOn, &p.Position, &p.Place.TimeOfDay, &p.Place.Category,
		(*jsonArray[streak.Target])(&p.Own.Targets), &p.Own.Step, (*jsonArray[int])(&p.Own.Amounts),
	}
}

func (t tx) Participant(habitID string, userID int64) (domain.Participant, error) {
	return get(t, participantFields, selectParticipant+`AND user_id = ?`, habitID, userID)
}

func (t tx) Participants(habitID string) ([]domain.Participant, error) {
	return list(t, participantFields, selectParticipant, habitID)
}

func (t tx) SaveParticipant(habitID string, p domain.Participant) error {
	return t.exec(`INSERT OR REPLACE INTO habit_members (habit_id, user_id, joined_on, position, time_of_day, category, targets, step, amounts) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		habitID, p.UserID, p.JoinedOn, p.Position, p.Place.TimeOfDay, p.Place.Category,
		jsonArray[streak.Target](p.Own.Targets), p.Own.Step, jsonArray[int](p.Own.Amounts))
}

func (t tx) RemoveParticipant(habitID string, userID int64) error {
	return t.exec(`DELETE FROM habit_members WHERE habit_id = ? AND user_id = ?`, habitID, userID)
}

func (t tx) LastPosition(userID int64) (int, error) {
	return get(t, column[int], `SELECT coalesce(max(position), 0) FROM habit_members WHERE user_id = ?`, userID)
}

func (t tx) CountHabits(userID int64) (int, error) {
	return get(t, column[int], `SELECT count(*) FROM habit_members WHERE user_id = ?`, userID)
}

func (t tx) Entries(habitID string, userID int64) (map[string]int, error) {
	return t.EntriesBetween(habitID, userID, "", "9999-12-31")
}

func (t tx) FirstEntry(habitID string, userID int64) (string, error) {
	return get(t, column[string], `SELECT coalesce(min(day), '') FROM entries WHERE habit_id = ? AND user_id = ?`, habitID, userID)
}

func (t tx) EntriesBetween(habitID string, userID int64, from, until string) (map[string]int, error) {
	type entry struct {
		day   string
		count int
	}
	rows, err := list(t, func(e *entry) []any { return []any{&e.day, &e.count} },
		`SELECT day, count FROM entries WHERE habit_id = ? AND user_id = ? AND day BETWEEN ? AND ?`, habitID, userID, from, until)
	entries := make(map[string]int, len(rows))
	for _, e := range rows {
		entries[e.day] = e.count
	}
	return entries, err
}

func (t tx) SetEntry(habitID string, userID int64, day string, count int) error {
	if count == 0 {
		return t.exec(`DELETE FROM entries WHERE habit_id = ? AND user_id = ? AND day = ?`, habitID, userID, day)
	}
	return t.exec(`INSERT INTO entries VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET count = excluded.count`, habitID, userID, day, count)
}

func (t tx) Notes(habitID string, userID int64) (map[string]string, error) {
	type note struct{ day, text string }
	rows, err := list(t, func(n *note) []any { return []any{&n.day, &n.text} },
		`SELECT day, text FROM notes WHERE habit_id = ? AND user_id = ?`, habitID, userID)
	notes := make(map[string]string, len(rows))
	for _, n := range rows {
		notes[n.day] = n.text
	}
	return notes, err
}

func (t tx) SetNote(habitID string, userID int64, day, text string) error {
	if text == "" {
		return t.exec(`DELETE FROM notes WHERE habit_id = ? AND user_id = ? AND day = ?`, habitID, userID, day)
	}
	return t.exec(`INSERT INTO notes VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET text = excluded.text`, habitID, userID, day, text)
}

func (t tx) AddEntries(habitID string, userID int64, entries map[string]int) error {
	return addDays(t, `INSERT INTO entries SELECT ?, ?, key, value FROM json_each(?)`, habitID, userID, entries)
}

func (t tx) AddNotes(habitID string, userID int64, notes map[string]string) error {
	return addDays(t, `INSERT INTO notes SELECT ?, ?, key, value FROM json_each(?)`, habitID, userID, notes)
}

// addDays inserts all days with one statement, because one for each would take many times as long.
func addDays[T any](t tx, query string, habitID string, userID int64, days map[string]T) error {
	if len(days) == 0 {
		return nil
	}
	data, err := json.Marshal(days)
	if err != nil {
		return err
	}
	return t.exec(query, habitID, userID, string(data))
}

func (t tx) MoveEntries(fromHabitID, toHabitID string, userID int64) error {
	if err := t.exec(`UPDATE entries SET habit_id = ? WHERE habit_id = ? AND user_id = ?`, toHabitID, fromHabitID, userID); err != nil {
		return err
	}
	if err := t.exec(`UPDATE OR REPLACE entry_changes SET habit_id = ? WHERE habit_id = ? AND user_id = ?`, toHabitID, fromHabitID, userID); err != nil {
		return err
	}
	return t.exec(`UPDATE notes SET habit_id = ? WHERE habit_id = ? AND user_id = ?`, toHabitID, fromHabitID, userID)
}

func (t tx) Shares(habitID string) ([]int64, error) {
	return list(t, column[int64], `SELECT group_id FROM habit_shares WHERE habit_id = ?`, habitID)
}

func (t tx) SetShares(habitID string, groupIDs []int64) error {
	if err := t.exec(`DELETE FROM habit_shares WHERE habit_id = ?`, habitID); err != nil {
		return err
	}
	for _, g := range groupIDs {
		if err := t.exec(`INSERT OR IGNORE INTO habit_shares VALUES (?, ?)`, habitID, g); err != nil {
			return err
		}
	}
	return nil
}

func (t tx) RemoveShares(groupID, userID int64) error {
	return t.exec(`DELETE FROM habit_shares WHERE group_id = ? AND habit_id IN (SELECT habit_id FROM habit_members WHERE user_id = ?)`, groupID, userID)
}
