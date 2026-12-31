package sqlite

import (
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func (t tx) SaveSubscription(s app.Session, p domain.Subscription) error {
	// Replaces the earlier one of the session and that of anyone who used this browser before.
	return t.exec(`INSERT OR REPLACE INTO push_subscriptions (user_id, session_id, expires_at, endpoint, public_key, auth, locale) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.ID, s.ExpiresAt.Unix(), p.Endpoint, p.PublicKey, p.Auth, p.Locale)
}

func (t tx) Subscriptions(userID int64, now time.Time) ([]domain.Subscription, error) {
	return list(t, func(p *domain.Subscription) []any {
		return []any{&p.ID, &p.SessionID, &p.Endpoint, &p.PublicKey, &p.Auth, &p.Locale}
	}, `SELECT id, session_id, endpoint, public_key, auth, locale FROM push_subscriptions WHERE user_id = ? AND expires_at > ? ORDER BY id DESC`,
		userID, now.Unix())
}

func (t tx) DeleteSubscription(id int64) error {
	return t.exec(`DELETE FROM push_subscriptions WHERE id = ?`, id)
}

func (t tx) DeleteSubscriptionOf(sessionID string) error {
	return t.exec(`DELETE FROM push_subscriptions WHERE session_id = ?`, sessionID)
}

func (t tx) SetTimeZone(userID int64, zone string) error {
	return t.exec(`UPDATE users SET time_zone = ? WHERE id = ?`, zone, userID)
}

func (t tx) Reminder(habitID string, userID int64) (string, error) {
	return get(t, column[string], `SELECT coalesce((SELECT time FROM reminders WHERE habit_id = ? AND user_id = ?), '')`, habitID, userID)
}

func (t tx) SaveReminder(r domain.Reminder, at, handledOn string) error {
	return t.exec(`INSERT OR REPLACE INTO reminders (user_id, habit_id, time, handled_on) VALUES (?, ?, ?, ?)`, r.UserID, r.HabitID, at, handledOn)
}

func (t tx) MarkReminder(r domain.Reminder, day string) error {
	return t.exec(`UPDATE reminders SET handled_on = ? WHERE habit_id = ? AND user_id = ? AND time = ?`, day, r.HabitID, r.UserID, r.At)
}

func (t tx) MoveReminder(fromHabitID, toHabitID string, userID int64) error {
	return t.exec(`UPDATE reminders SET habit_id = ? WHERE habit_id = ? AND user_id = ?`, toHabitID, fromHabitID, userID)
}

func (t tx) RemoveReminder(habitID string, userID int64) error {
	return t.exec(`DELETE FROM reminders WHERE habit_id = ? AND user_id = ?`, habitID, userID)
}

func (t tx) ReminderZones() ([]string, error) {
	return list(t, column[string], `SELECT DISTINCT time_zone FROM users WHERE id IN (SELECT user_id FROM reminders)`)
}

func (t tx) DueReminders(zone, from, until, day string, now time.Time) ([]domain.Reminder, error) {
	return list(t, func(r *domain.Reminder) []any { return []any{&r.HabitID, &r.UserID, &r.At} },
		`SELECT r.habit_id, r.user_id, r.time FROM reminders r
		JOIN users u ON u.id = r.user_id
		JOIN habits h ON h.id = r.habit_id
		JOIN habit_members m ON m.habit_id = r.habit_id AND m.user_id = r.user_id
		WHERE r.time BETWEEN ? AND ? AND r.handled_on < ? AND u.time_zone = ? AND NOT h.archived
			AND EXISTS (SELECT 1 FROM push_subscriptions p WHERE p.user_id = r.user_id AND p.expires_at > ?)
		ORDER BY m.position, r.habit_id`, from, until, day, zone, now.Unix())
}
