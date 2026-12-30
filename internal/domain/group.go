package domain

import (
	"strings"
	"unicode/utf8"
)

type Group struct {
	ID          int64
	Name        string
	OwnerID     int64
	JoinToken   string
	MemberCount int
}

func (g *Group) Rename(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return ErrInvalid
	}
	g.Name = name
	return nil
}

type Member struct {
	ID          int64
	Username    string
	Description string // only filled for the members of a group
	Avatar      string // see User
}
