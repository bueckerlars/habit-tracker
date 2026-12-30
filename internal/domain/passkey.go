package domain

import (
	"strings"
	"unicode/utf8"
)

// MaxPasskeys is how many passkeys one user can have.
const MaxPasskeys = 20

// Passkey lets a user log in without the password.
type Passkey struct {
	ID           int64
	UserID       int64
	Name         string
	CredentialID []byte
	Credential   []byte // public key and state, in the format of the passkey adapter
	CreatedAt    int64  // Unix time
}

func (p *Passkey) Rename(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 50 {
		return ErrInvalid
	}
	p.Name = name
	return nil
}
