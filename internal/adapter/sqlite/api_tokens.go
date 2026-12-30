package sqlite

import (
	"time"

	"habit-tracker/internal/domain"
)

const selectAPIToken = `SELECT id, user_id, name, can_log, created_at, last_used FROM api_tokens `

func apiTokenFields(t *domain.APIToken) []any {
	return []any{&t.ID, &t.UserID, &t.Name, &t.CanLog, &t.CreatedAt, &t.LastUsed}
}

func (t tx) APITokensOf(userID int64) ([]domain.APIToken, error) {
	return list(t, apiTokenFields, selectAPIToken+`WHERE user_id = ? ORDER BY id`, userID)
}

func (t tx) APITokenByHash(hash string) (domain.APIToken, error) {
	return get(t, apiTokenFields, selectAPIToken+`WHERE token_hash = ?`, hash)
}

func (t tx) AddAPIToken(token domain.APIToken, hash string) error {
	return t.exec(`INSERT INTO api_tokens (user_id, name, can_log, token_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		token.UserID, token.Name, token.CanLog, hash, token.CreatedAt)
}

func (t tx) SetAPITokenUsed(id int64, at time.Time) error {
	return t.exec(`UPDATE api_tokens SET last_used = ? WHERE id = ?`, at.Unix(), id)
}

func (t tx) DeleteAPIToken(id int64) error { return t.exec(`DELETE FROM api_tokens WHERE id = ?`, id) }

func (t tx) DeleteAPITokensOf(userID int64) error {
	return t.exec(`DELETE FROM api_tokens WHERE user_id = ?`, userID)
}
