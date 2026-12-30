package sqlite

import "habit-tracker/internal/domain"

const selectPasskey = `SELECT id, user_id, name, credential_id, credential, created_at FROM passkeys `

func passkeyFields(p *domain.Passkey) []any {
	return []any{&p.ID, &p.UserID, &p.Name, &p.CredentialID, &p.Credential, &p.CreatedAt}
}

func (t tx) PasskeysOf(userID int64) ([]domain.Passkey, error) {
	return list(t, passkeyFields, selectPasskey+`WHERE user_id = ? ORDER BY id`, userID)
}

func (t tx) PasskeyByCredential(credentialID []byte) (domain.Passkey, error) {
	return get(t, passkeyFields, selectPasskey+`WHERE credential_id = ?`, credentialID)
}

func (t tx) AddPasskey(p domain.Passkey) error {
	return t.exec(`INSERT INTO passkeys (user_id, name, credential_id, credential, created_at) VALUES (?, ?, ?, ?, ?)`,
		p.UserID, p.Name, p.CredentialID, p.Credential, p.CreatedAt)
}

func (t tx) UpdatePasskey(p domain.Passkey) error {
	return t.exec(`UPDATE passkeys SET name = ?, credential = ? WHERE id = ?`, p.Name, p.Credential, p.ID)
}

func (t tx) DeletePasskey(id int64) error { return t.exec(`DELETE FROM passkeys WHERE id = ?`, id) }

func (t tx) DeletePasskeysOf(userID int64) error {
	return t.exec(`DELETE FROM passkeys WHERE user_id = ?`, userID)
}
