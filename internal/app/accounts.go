package app

import (
	"context"
	"errors"
	"time"

	"habit-tracker/internal/domain"
)

const (
	inviteTime = 7 * 24 * time.Hour
	resetTime  = 24 * time.Hour
)

func (a *App) RegistrationMode(ctx context.Context) (domain.RegistrationMode, error) {
	return query(ctx, a, Tx.RegistrationMode)
}

// Password hashing is slow on purpose, so it always happens outside of
// transactions, which run one at a time.

// Register creates a user as far as the registration mode allows it. The first one becomes admin.
func (a *App) Register(ctx context.Context, username, password, invite string) (u domain.User, err error) {
	mode, err := a.RegistrationMode(ctx)
	if err != nil {
		return
	}
	if mode == domain.RegistrationClosed {
		return u, domain.ErrRegistrationClosed
	}
	if err = domain.CheckUsername(username); err != nil {
		return
	}
	hash, err := a.hashPassword(password)
	if err != nil {
		return
	}
	return query(ctx, a, func(tx Tx) (u domain.User, err error) {
		mode, err := tx.RegistrationMode() // may have changed while hashing
		if err != nil {
			return
		}
		switch mode {
		case domain.RegistrationClosed:
			return u, domain.ErrRegistrationClosed
		case domain.RegistrationInvite:
			valid, err := tx.UseInvite(hashToken(invite), a.now())
			if err != nil {
				return u, err
			}
			if !valid {
				return u, domain.ErrBadLink
			}
		}
		if _, err = tx.UserByName(username); err == nil {
			return u, domain.ErrUsernameTaken
		} else if !errors.Is(err, domain.ErrNotFound) {
			return
		}
		u = domain.User{Username: username, IsAdmin: mode == domain.RegistrationSetup, PasswordHash: hash, TokenVersion: 1}
		u.ID, err = tx.AddUser(u)
		return
	})
}

func (a *App) hashPassword(password string) (string, error) {
	if err := domain.CheckPassword(password); err != nil {
		return "", err
	}
	return a.hasher.Hash(password)
}

func (a *App) Login(ctx context.Context, username, password string) (domain.User, error) {
	if domain.CheckUsername(username) != nil {
		return domain.User{}, domain.ErrLogin // cannot exist, and must not fill up the limiter
	}
	if !a.limiter.attempt(username, a.now()) {
		return domain.User{}, domain.ErrTooManyAttempts
	}
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) { return tx.UserByName(username) })
	if errors.Is(err, domain.ErrNotFound) {
		u.PasswordHash = a.dummyHash // same response time as for an existing user
	} else if err != nil {
		return domain.User{}, err
	}
	if !a.hasher.Matches(u.PasswordHash, password) || u.ID == 0 {
		return domain.User{}, domain.ErrLogin
	}
	a.limiter.clear(username)
	return u, nil
}

// Authenticate returns the user of a session, or ErrLoginRequired if the session has ended.
func (a *App) Authenticate(ctx context.Context, userID int64, tokenVersion int) (domain.User, error) {
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(userID) })
	if errors.Is(err, domain.ErrNotFound) || err == nil && u.TokenVersion != tokenVersion {
		return domain.User{}, domain.ErrLoginRequired
	}
	return u, err
}

// ChangePassword returns the user with the new token version.
func (a *App) ChangePassword(ctx context.Context, actor Actor, current, next string) (domain.User, error) {
	confirmed, err := a.confirmPassword(ctx, actor, current)
	if err != nil {
		return confirmed, err
	}
	hash, err := a.hashPassword(next)
	if err != nil {
		return confirmed, err
	}
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := unchanged(tx, confirmed)
		if err != nil {
			return u, err
		}
		return savePassword(tx, u, hash)
	})
}

func (a *App) confirmPassword(ctx context.Context, actor Actor, password string) (domain.User, error) {
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(actor.UserID) })
	if err == nil && !a.hasher.Matches(u.PasswordHash, password) {
		err = domain.ErrPassword
	}
	return u, err
}

// unchanged reloads a user and fails if their password changed since it was confirmed.
func unchanged(tx Tx, confirmed domain.User) (domain.User, error) {
	u, err := tx.User(confirmed.ID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && u.TokenVersion != confirmed.TokenVersion {
		err = domain.ErrLoginRequired
	}
	return u, err
}

// savePassword also voids any open reset link.
func savePassword(tx Tx, u domain.User, hash string) (domain.User, error) {
	u.SetPassword(hash)
	if err := tx.UpdateUser(u); err != nil {
		return u, err
	}
	return u, tx.DeleteReset(u.ID)
}

func (a *App) ResetPassword(ctx context.Context, token, password string) (domain.User, error) {
	hash, err := a.hashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.UserByReset(hashToken(token), a.now())
		if errors.Is(err, domain.ErrNotFound) {
			return u, domain.ErrBadLink
		} else if err != nil {
			return u, err
		}
		return savePassword(tx, u, hash)
	})
	if err == nil {
		a.limiter.clear(u.Username)
	}
	return u, err
}

// DeleteOwnAccount deletes the actor's account after checking the password.
func (a *App) DeleteOwnAccount(ctx context.Context, actor Actor, password string) error {
	confirmed, err := a.confirmPassword(ctx, actor, password)
	if err != nil {
		return err
	}
	return a.run(ctx, func(tx Tx) error {
		u, err := unchanged(tx, confirmed)
		if err != nil {
			return err
		}
		return deleteUser(tx, u)
	})
}

// deleteUser hands owned groups to the longest-standing other member and removes everything else.
func deleteUser(tx Tx, u domain.User) error {
	if err := keepAnAdmin(tx, u); err != nil {
		return err
	}
	groups, err := tx.GroupsOwnedBy(u.ID)
	if err != nil {
		return err
	}
	for _, g := range groups {
		if err := releaseGroup(tx, g); err != nil {
			return err
		}
	}
	if err := tx.DeletePersonalHabits(u.ID); err != nil {
		return err
	}
	return tx.DeleteUser(u.ID)
}

// releaseGroup replaces the owner, or deletes the group if nobody else is in it.
func releaseGroup(tx Tx, g domain.Group) error {
	members, err := tx.Members(g.ID)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.ID != g.OwnerID {
			g.OwnerID = m.ID
			return tx.UpdateGroup(g)
		}
	}
	return tx.DeleteGroup(g.ID)
}

// keepAnAdmin fails if u is the only admin.
func keepAnAdmin(tx Tx, u domain.User) error {
	users, err := tx.AllUsers()
	if err != nil {
		return err
	}
	for _, other := range users {
		if other.IsAdmin && other.ID != u.ID {
			return nil
		}
	}
	if u.IsAdmin {
		return domain.ErrLastAdmin
	}
	return nil
}
