package sqlite

import (
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func (t tx) RevokeSession(id string, expiresAt time.Time) error {
	if err := t.exec(`DELETE FROM sessions WHERE token_id = ?`, id); err != nil {
		return err
	}
	if err := t.DeleteSubscriptionOf(id); err != nil {
		return err
	}
	return t.exec(`INSERT OR IGNORE INTO revoked_sessions VALUES (?, ?)`, id, expiresAt.Unix())
}

func (t tx) SessionRevoked(id string) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM revoked_sessions WHERE id = ?)`, id)
}

func (t tx) DeleteExpiredSessions(now time.Time) error {
	if err := t.exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return err
	}
	if err := t.exec(`DELETE FROM push_subscriptions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return err
	}
	return t.exec(`DELETE FROM revoked_sessions WHERE expires_at <= ?`, now.Unix())
}

func (t tx) SessionUsed(id string) (time.Time, error) {
	used, err := get(t, column[int64], `SELECT coalesce((SELECT last_used FROM sessions WHERE token_id = ?), 0)`, id)
	return time.Unix(used, 0), err
}

func (t tx) SaveSession(s app.Session, now time.Time) error {
	return t.exec(`INSERT INTO sessions (user_id, token_id, user_agent, last_used, expires_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (token_id) DO UPDATE SET user_agent = excluded.user_agent, last_used = excluded.last_used`,
		s.UserID, s.ID, s.UserAgent, now.Unix(), s.ExpiresAt.Unix())
}

func (t tx) TrimSessions(userID int64, keep int) error {
	return t.exec(`DELETE FROM sessions WHERE id IN (
		SELECT id FROM sessions WHERE user_id = ? ORDER BY last_used DESC, id DESC LIMIT -1 OFFSET ?)`, userID, keep)
}

func (t tx) DeleteSessionsOf(userID int64) error {
	if err := t.exec(`DELETE FROM push_subscriptions WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return t.exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
}

func (t tx) Devices(userID int64, currentSession string, now time.Time) ([]domain.Device, error) {
	return list(t, func(d *domain.Device) []any {
		return []any{&d.ID, &d.SessionID, &d.UserAgent, &d.LastUsed, &d.ExpiresAt}
	}, `SELECT id, token_id, user_agent, last_used, expires_at FROM sessions WHERE user_id = ? AND expires_at > ?
		ORDER BY token_id = ? DESC, last_used DESC, id DESC`, userID, now.Unix(), currentSession)
}
