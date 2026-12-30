package sqlite

import (
	"time"

	"habit-tracker/internal/domain"
)

func (t tx) EntryCount(e domain.EntryID) (int, error) {
	return get(t, column[int], `SELECT count FROM entries WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
}

func (t tx) EntryChanged(e domain.EntryID) (time.Time, error) {
	at, err := get(t, column[int64], `SELECT coalesce(max(changed_at), 0) FROM entry_changes WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
	return time.UnixMilli(at), err
}

func (t tx) SaveEntryChange(e domain.EntryID, at time.Time) error {
	return t.exec(`INSERT OR REPLACE INTO entry_changes VALUES (?, ?, ?, ?)`, e.HabitID, e.UserID, e.Day, at.UnixMilli())
}

func (t tx) DeleteEntryChanges(before time.Time) error {
	return t.exec(`DELETE FROM entry_changes WHERE changed_at < ?`, before.UnixMilli())
}

func (t tx) Reactions(e domain.EntryID) ([]domain.Reaction, error) {
	return list(t, func(r *domain.Reaction) []any { return []any{&r.User.ID, &r.User.Username, &r.Emoji} },
		`SELECT u.id, u.username, r.emoji FROM reactions r JOIN users u ON u.id = r.user_id
		WHERE r.habit_id = ? AND r.owner_id = ? AND r.day = ? ORDER BY r.rowid`, e.HabitID, e.UserID, e.Day)
}

func (t tx) AddReaction(e domain.EntryID, userID int64, emoji string, at time.Time) error {
	return t.exec(`INSERT INTO reactions (habit_id, owner_id, day, user_id, emoji, created_at) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		e.HabitID, e.UserID, e.Day, userID, emoji, at.UnixMilli())
}

func (t tx) RemoveReaction(e domain.EntryID, userID int64, emoji string) error {
	return t.exec(`DELETE FROM reactions WHERE habit_id = ? AND owner_id = ? AND day = ? AND user_id = ? AND emoji = ?`,
		e.HabitID, e.UserID, e.Day, userID, emoji)
}

func (t tx) Comments(e domain.EntryID) ([]domain.Comment, error) {
	type row struct {
		domain.Comment
		createdAt int64
	}
	rows, err := list(t, func(r *row) []any {
		return []any{&r.ID, &r.ParentID, &r.ReplyTo.ID, &r.ReplyTo.Username, &r.User.ID, &r.User.Username, &r.User.Avatar, &r.Text, &r.createdAt}
	},
		`SELECT c.id, coalesce(c.parent_id, 0), coalesce(r.id, 0), coalesce(r.username, ''), u.id, u.username, u.avatar, c.text, c.created_at
		FROM comments c JOIN users u ON u.id = c.user_id LEFT JOIN users r ON r.id = c.reply_to
		WHERE c.habit_id = ? AND c.owner_id = ? AND c.day = ? ORDER BY c.id`, e.HabitID, e.UserID, e.Day)
	out := make([]domain.Comment, len(rows))
	for i, r := range rows {
		r.CreatedAt = time.UnixMilli(r.createdAt)
		out[i] = r.Comment
	}
	return out, err
}

func (t tx) AddComment(e domain.EntryID, c domain.Comment) error {
	return t.exec(`INSERT INTO comments (habit_id, owner_id, day, parent_id, reply_to, user_id, text, created_at)
		VALUES (?, ?, ?, nullif(?, 0), nullif(?, 0), ?, ?, ?)`,
		e.HabitID, e.UserID, e.Day, c.ParentID, c.ReplyTo.ID, c.User.ID, c.Text, c.CreatedAt.UnixMilli())
}

func (t tx) DeleteComment(id int64) error { return t.exec(`DELETE FROM comments WHERE id = ?`, id) }

func (t tx) CommentLikes(e domain.EntryID) (map[int64][]domain.Member, error) {
	type row struct {
		domain.Member
		comment int64
	}
	rows, err := list(t, func(r *row) []any { return []any{&r.comment, &r.ID, &r.Username} },
		`SELECT c.id, u.id, u.username FROM comments c JOIN comment_likes l ON l.comment_id = c.id JOIN users u ON u.id = l.user_id
		WHERE c.habit_id = ? AND c.owner_id = ? AND c.day = ? ORDER BY l.rowid`, e.HabitID, e.UserID, e.Day)
	out := map[int64][]domain.Member{}
	for _, r := range rows {
		out[r.comment] = append(out[r.comment], r.Member)
	}
	return out, err
}

func (t tx) LikeComment(id, userID int64, at time.Time) error {
	return t.exec(`INSERT INTO comment_likes (comment_id, user_id, created_at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, id, userID, at.UnixMilli())
}

func (t tx) UnlikeComment(id, userID int64) error {
	return t.exec(`DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?`, id, userID)
}

func (t tx) Photo(e domain.EntryID) (domain.Photo, error) {
	p, err := get(t, func(p *domain.Photo) []any { return []any{&p.ID, &p.Version} },
		`SELECT coalesce(max(id), 0), coalesce(max(version), '') FROM photos WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
	p.Entry = e
	return p, err
}

func (t tx) PhotoImage(e domain.EntryID) ([]byte, error) {
	return get(t, column[[]byte], `SELECT image FROM photos WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
}

func (t tx) SavePhoto(p domain.Photo, image []byte, createdAt time.Time) error {
	return t.exec(`INSERT OR REPLACE INTO photos (habit_id, user_id, day, version, created_at, image) VALUES (?, ?, ?, ?, ?, ?)`,
		p.Entry.HabitID, p.Entry.UserID, p.Entry.Day, p.Version, createdAt.Unix(), image)
}

func (t tx) DeletePhoto(e domain.EntryID) error {
	return t.exec(`DELETE FROM photos WHERE habit_id = ? AND user_id = ? AND day = ?`, e.HabitID, e.UserID, e.Day)
}

func (t tx) PhotosOf(userID int64) ([]domain.Photo, error) {
	return list(t, func(p *domain.Photo) []any {
		return []any{&p.ID, &p.Entry.HabitID, &p.Entry.UserID, &p.Entry.Day, &p.Version}
	}, `SELECT id, habit_id, user_id, day, version FROM photos WHERE user_id = ? ORDER BY day, id`, userID)
}

func (t tx) CountPhotos(userID int64) (int, error) {
	return get(t, column[int], `SELECT count(*) FROM photos WHERE user_id = ?`, userID)
}

// The condition matches requireVisible in the core.
func (t tx) FeedPhotos(userID, beforeID int64, limit int) ([]domain.Photo, error) {
	return list(t, func(p *domain.Photo) []any {
		return []any{&p.ID, &p.Entry.HabitID, &p.Entry.UserID, &p.Entry.Day, &p.Version}
	}, `WITH mine AS (SELECT group_id FROM group_members WHERE user_id = ?)
		SELECT p.id, p.habit_id, p.user_id, p.day, p.version FROM photos p JOIN habits h ON h.id = p.habit_id
		WHERE p.id < ? AND (h.group_id IN mine OR h.group_id IS NULL AND NOT h.archived
			AND EXISTS (SELECT 1 FROM habit_shares WHERE habit_id = h.id AND group_id IN mine))
		ORDER BY p.id DESC LIMIT ?`, userID, beforeID, limit)
}
