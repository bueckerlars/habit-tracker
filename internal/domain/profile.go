package domain

import (
	"bytes"
	"image/jpeg"
	"strings"
	"unicode/utf8"
)

const (
	maxAvatarBytes = 46 << 10 // as base64 it must fit into a request
	maxAvatarSide  = 512
)

// SetProfile changes what other people see. Only the username is required.
func (u *User) SetProfile(username, description string) error {
	if err := CheckUsername(username); err != nil {
		return err
	}
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > 200 {
		return ErrInvalid
	}
	u.Username, u.Description = username, description
	return nil
}

// CheckAvatar accepts small JPEG pictures. The browser shrinks and converts them before.
func CheckAvatar(image []byte) error {
	config, err := jpeg.DecodeConfig(bytes.NewReader(image))
	if err != nil || len(image) > maxAvatarBytes || max(config.Width, config.Height) > maxAvatarSide {
		return ErrInvalidImage
	}
	return nil
}
