package sqlite

import (
	"time"

	"habit-tracker/internal/domain"
)

func (t tx) NewsSeen(userID int64) (time.Time, error) {
	seen, err := get(t, column[int64], `SELECT news_seen_at FROM users WHERE id = ?`, userID)
	return time.UnixMilli(seen), err
}

func (t tx) SetNewsSeen(userID int64, at time.Time) error {
	return t.exec(`UPDATE users SET news_seen_at = ? WHERE id = ?`, at.UnixMilli(), userID)
}

func (t tx) News(userID int64, limit int) ([]domain.News, error) {
	type row struct {
		domain.News
		createdAt int64
	}
	rows, err := list(t, func(r *row) []any {
		return []any{
			&r.Kind, &r.User.ID, &r.User.Username, &r.User.Avatar, &r.Owner.ID, &r.Owner.Username, &r.HabitID, &r.HabitName, &r.HabitEmoji,
			&r.HabitColor, &r.HabitArchived,
			&r.Day, &r.Text, &r.createdAt,
		}
	}, `WITH news AS (
			SELECT 'reaction' AS kind, user_id, habit_id, owner_id, day, emoji AS text, created_at FROM reactions WHERE owner_id = ?1
			UNION ALL
			SELECT iif(reply_to = ?1, 'reply', 'comment'), user_id, habit_id, owner_id, day, text, created_at
			FROM comments WHERE owner_id = ?1 OR reply_to = ?1
			UNION ALL
			SELECT 'like', l.user_id, c.habit_id, c.owner_id, c.day, c.text, l.created_at
			FROM comments c JOIN comment_likes l ON l.comment_id = c.id WHERE c.user_id = ?1
			UNION ALL
			SELECT 'nudge', from_id, NULL, to_id, day, '', created_at FROM nudges WHERE to_id = ?1
		)
		SELECT n.kind, u.id, u.username, u.avatar, o.id, o.username, coalesce(h.id, ''), coalesce(h.name, ''), coalesce(h.emoji, ''), coalesce(h.color, ''), coalesce(h.archived, 0), n.day, n.text, n.created_at
		FROM news n JOIN users u ON u.id = n.user_id JOIN users o ON o.id = n.owner_id LEFT JOIN habits h ON h.id = n.habit_id
		WHERE n.user_id <> ?1 ORDER BY n.created_at DESC LIMIT ?2`, userID, limit)
	out := make([]domain.News, len(rows))
	for i, r := range rows {
		r.CreatedAt = time.UnixMilli(r.createdAt)
		out[i] = r.News
	}
	return out, err
}
