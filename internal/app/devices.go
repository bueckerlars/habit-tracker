package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"habit-tracker/internal/domain"
)

const (
	usedInterval = time.Hour // how exactly the last use is known
	maxUserAgent = 300
	keptSessions = 1000 // per user; one that is dropped writes itself back on its next request
)

// SaveSession lists a session among the devices of its user, or notes that it was used.
// It fails with ErrLoginRequired if the session has ended, so that none can come back.
func (a *App) SaveSession(ctx context.Context, s Session) error {
	s.UserAgent = strings.ToValidUTF8(s.UserAgent[:min(len(s.UserAgent), maxUserAgent)], "")
	return a.run(ctx, func(tx Tx) error {
		if _, err := activeUser(tx, s); err != nil {
			return err
		}
		if err := tx.DeleteExpiredSessions(a.now()); err != nil {
			return err
		}
		if err := tx.SaveSession(s, a.now()); err != nil {
			return err
		}
		return tx.TrimSessions(s.UserID, keptSessions)
	})
}

// Devices returns where the user of a session is logged in, starting with that session.
func (a *App) Devices(ctx context.Context, s Session) ([]domain.Device, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Device, error) {
		devices, err := tx.Devices(s.UserID, s.ID, a.now())
		return devices[:min(len(devices), domain.MaxDevices)], err
	})
}

func (a *App) LogoutDevice(ctx context.Context, s Session, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		own, err := tx.Devices(s.UserID, s.ID, a.now())
		if err != nil {
			return err
		}
		i := slices.IndexFunc(own, func(d domain.Device) bool { return d.ID == id })
		if i < 0 {
			return domain.ErrNotFound
		}
		return tx.RevokeSession(own[i].SessionID, time.Unix(own[i].ExpiresAt, 0))
	})
}

// LogoutOthers ends all sessions, even those that are not listed. The returned
// user has a new token version, with which the caller starts the next session.
func (a *App) LogoutOthers(ctx context.Context, s Session) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := activeUser(tx, s) // may have been logged out a moment ago
		if err != nil {
			return u, err
		}
		u.TokenVersion++
		if err := tx.UpdateUser(u); err != nil {
			return u, err
		}
		return u, tx.DeleteSessionsOf(u.ID)
	})
}
