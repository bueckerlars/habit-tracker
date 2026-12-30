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

func (t tx) News(ownerID int64, limit int) ([]domain.News, error) {
	type row struct {
		domain.News
		createdAt int64
	}
	rows, err := list(t, func(r *row) []any {
		return []any{
			&r.User.ID, &r.User.Username, &r.User.Avatar, &r.HabitID, &r.HabitName, &r.HabitEmoji,
			&r.HabitColor, &r.HabitArchived,
			&r.Day, &r.Reaction, &r.Comment, &r.createdAt,
		}
	}, `WITH news AS (
			SELECT user_id, habit_id, day, emoji AS reaction, '' AS comment, created_at FROM reactions WHERE owner_id = ?1
			UNION ALL
			SELECT user_id, habit_id, day, '', text, created_at FROM comments WHERE owner_id = ?1
		)
		SELECT u.id, u.username, u.avatar, h.id, h.name, h.emoji, h.color, h.archived, n.day, n.reaction, n.comment, n.created_at
		FROM news n JOIN users u ON u.id = n.user_id JOIN habits h ON h.id = n.habit_id
		WHERE n.user_id <> ?1 ORDER BY n.created_at DESC LIMIT ?2`, ownerID, limit)
	out := make([]domain.News, len(rows))
	for i, r := range rows {
		r.CreatedAt = time.UnixMilli(r.createdAt)
		out[i] = r.News
	}
	return out, err
}
