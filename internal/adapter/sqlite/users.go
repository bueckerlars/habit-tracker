package sqlite

import (
	"time"

	"habit-tracker/internal/domain"
)

const selectUser = `SELECT u.id, u.username, u.description, u.avatar, u.is_admin, u.welcomed, u.password_hash, u.token_version FROM users u `

func userFields(u *domain.User) []any {
	return []any{&u.ID, &u.Username, &u.Description, &u.Avatar, &u.IsAdmin, &u.Welcomed, &u.PasswordHash, &u.TokenVersion}
}

func (t tx) User(id int64) (domain.User, error) {
	return get(t, userFields, selectUser+`WHERE u.id = ?`, id)
}

func (t tx) UserByName(name string) (domain.User, error) {
	return get(t, userFields, selectUser+`WHERE u.username = ?`, name)
}

func (t tx) AllUsers() ([]domain.User, error) {
	return list(t, userFields, selectUser+`ORDER BY u.id`)
}

func (t tx) AddUser(u domain.User) (int64, error) {
	return t.insert(`INSERT INTO users (username, password_hash, is_admin, welcomed, token_version) VALUES (?, ?, ?, ?, ?)`,
		u.Username, u.PasswordHash, u.IsAdmin, u.Welcomed, u.TokenVersion)
}

func (t tx) UpdateUser(u domain.User) error {
	return t.exec(`UPDATE users SET username = ?, description = ?, avatar = ?, password_hash = ?, is_admin = ?, welcomed = ?, token_version = ? WHERE id = ?`,
		u.Username, u.Description, u.Avatar, u.PasswordHash, u.IsAdmin, u.Welcomed, u.TokenVersion, u.ID)
}

func (t tx) DeleteUser(id int64) error { return t.exec(`DELETE FROM users WHERE id = ?`, id) }

func (t tx) Avatar(userID int64) ([]byte, error) {
	return get(t, column[[]byte], `SELECT image FROM avatars WHERE user_id = ?`, userID)
}

func (t tx) SaveAvatar(userID int64, image []byte) error {
	return t.exec(`INSERT OR REPLACE INTO avatars VALUES (?, ?)`, userID, image)
}

func (t tx) DeleteAvatar(userID int64) error {
	return t.exec(`DELETE FROM avatars WHERE user_id = ?`, userID)
}

func (t tx) SaveReset(userID int64, tokenHash string, expiresAt time.Time) error {
	return t.exec(`INSERT OR REPLACE INTO password_resets VALUES (?, ?, ?)`, tokenHash, userID, expiresAt.Unix())
}

func (t tx) UserByReset(tokenHash string, now time.Time) (domain.User, error) {
	return get(t, userFields, selectUser+`JOIN password_resets r ON r.user_id = u.id WHERE r.token_hash = ? AND r.expires_at > ?`,
		tokenHash, now.Unix())
}

func (t tx) DeleteReset(userID int64) error {
	return t.exec(`DELETE FROM password_resets WHERE user_id = ?`, userID)
}

func (t tx) RevokeSession(id string, expiresAt time.Time) error {
	return t.exec(`INSERT OR IGNORE INTO revoked_sessions VALUES (?, ?)`, id, expiresAt.Unix())
}

func (t tx) SessionRevoked(id string) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM revoked_sessions WHERE id = ?)`, id)
}

func (t tx) DeleteExpiredSessions(now time.Time) error {
	return t.exec(`DELETE FROM revoked_sessions WHERE expires_at <= ?`, now.Unix())
}

func (t tx) RegistrationMode() (domain.RegistrationMode, error) {
	return get(t, column[domain.RegistrationMode], `SELECT CASE WHEN EXISTS (SELECT 1 FROM users)
		THEN coalesce((SELECT value FROM settings WHERE key = 'registration'), ?) ELSE ? END`,
		string(domain.RegistrationClosed), string(domain.RegistrationSetup))
}

func (t tx) SetRegistrationMode(mode domain.RegistrationMode) error {
	return t.exec(`INSERT OR REPLACE INTO settings VALUES ('registration', ?)`, string(mode))
}

func (t tx) Invites(now time.Time) ([]domain.Invite, error) {
	return list(t, func(i *domain.Invite) []any { return []any{&i.ID, &i.ExpiresAt} },
		`SELECT id, expires_at FROM invites WHERE expires_at > ? ORDER BY id`, now.Unix())
}

func (t tx) AddInvite(tokenHash string, expiresAt time.Time) error {
	return t.exec(`INSERT INTO invites (token_hash, expires_at) VALUES (?, ?)`, tokenHash, expiresAt.Unix())
}

func (t tx) InviteValid(tokenHash string, now time.Time) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM invites WHERE token_hash = ? AND expires_at > ?)`, tokenHash, now.Unix())
}

func (t tx) DeleteInviteByToken(tokenHash string) error {
	return t.exec(`DELETE FROM invites WHERE token_hash = ?`, tokenHash)
}

func (t tx) DeleteInvite(id int64) error { return t.exec(`DELETE FROM invites WHERE id = ?`, id) }

func (t tx) DeleteExpiredInvites(now time.Time) error {
	return t.exec(`DELETE FROM invites WHERE expires_at <= ?`, now.Unix())
}
