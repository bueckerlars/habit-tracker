// Package bcrypt implements app.Hasher.
package bcrypt

import "golang.org/x/crypto/bcrypt"

type Hasher struct {
	Cost int // 0 means the default
}

func (h Hasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.Cost)
	return string(hash), err
}

func (Hasher) Matches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
