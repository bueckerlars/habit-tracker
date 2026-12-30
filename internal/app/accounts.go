package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"habit-tracker/internal/domain"
)

const (
	inviteTime = 7 * 24 * time.Hour
	resetTime  = 24 * time.Hour
)

func (a *App) RegistrationMode(ctx context.Context) (domain.RegistrationMode, error) {
	return view(ctx, a, Tx.RegistrationMode)
}

// Password hashing is slow on purpose, so it always happens outside of
// transactions, which run one at a time.

// Register creates a user as far as the registration mode allows it. The first one becomes admin.
func (a *App) Register(ctx context.Context, client, username, password, invite string) (u domain.User, err error) {
	// Check everything once before the slow hashing, so that strangers cannot keep the server busy.
	mode, err := view(ctx, a, func(tx Tx) (domain.RegistrationMode, error) { return a.admit(tx, invite) })
	if err != nil {
		return
	}
	if err = domain.CheckUsername(username); err != nil {
		return
	}
	if err = domain.CheckPassword(password); err != nil {
		return
	}
	if mode == domain.RegistrationOpen {
		if err = a.limiter.attempt("register "+client, a.now()); err != nil {
			return
		}
	}
	hash, err := a.hash(ctx, password)
	if err != nil {
		return
	}
	return query(ctx, a, func(tx Tx) (u domain.User, err error) {
		mode, err := a.admit(tx, invite) // may have changed while hashing
		if err != nil {
			return
		}
		if _, err = tx.UserByName(username); err == nil {
			return u, domain.ErrUsernameTaken
		} else if !errors.Is(err, domain.ErrNotFound) {
			return
		}
		if mode == domain.RegistrationInvite {
			if err = tx.DeleteInviteByToken(hashToken(invite)); err != nil {
				return
			}
		}
		u = domain.User{Username: username, IsAdmin: mode == domain.RegistrationSetup, PasswordHash: hash, TokenVersion: 1}
		u.ID, err = tx.AddUser(u)
		return
	})
}

// admit returns the registration mode if it lets someone with this invite in.
func (a *App) admit(tx Tx, invite string) (domain.RegistrationMode, error) {
	mode, err := tx.RegistrationMode()
	if err != nil {
		return mode, err
	}
	switch mode {
	case domain.RegistrationClosed:
		return mode, domain.ErrRegistrationClosed
	case domain.RegistrationInvite:
		valid, err := tx.InviteValid(hashToken(invite), a.now())
		if err == nil && !valid {
			err = domain.ErrBadLink
		}
		return mode, err
	}
	return mode, nil
}

func (a *App) hash(ctx context.Context, password string) (hash string, err error) {
	if busy := a.hashing.do(ctx, func() { hash, err = a.hasher.Hash(password) }); busy != nil {
		return "", busy
	}
	return
}

func (a *App) matches(ctx context.Context, hash, password string) (ok bool, err error) {
	err = a.hashing.do(ctx, func() { ok = a.hasher.Matches(hash, password) })
	return
}

// loginKey limits guesses per client and username. Counting per username alone
// would let strangers lock someone out.
func loginKey(client, username string) string {
	return "login " + client + " " + strings.ToLower(username)
}

func (a *App) Login(ctx context.Context, client, username, password string) (domain.User, error) {
	if domain.CheckUsername(username) != nil {
		return domain.User{}, domain.ErrLogin // cannot exist
	}
	if err := a.limiter.attempt(loginKey(client, username), a.now()); err != nil {
		return domain.User{}, err
	}
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.UserByName(username) })
	if errors.Is(err, domain.ErrNotFound) {
		u.PasswordHash = a.dummyHash // same response time as for an existing user
	} else if err != nil {
		return domain.User{}, err
	}
	ok, err := a.matches(ctx, u.PasswordHash, password)
	if err != nil {
		return domain.User{}, err
	}
	if !ok || u.ID == 0 {
		return domain.User{}, domain.ErrLogin
	}
	a.limiter.clear(loginKey(client, username))
	return u, nil
}

// Session is what a client proves to be signed in with.
type Session struct {
	ID           string
	UserID       int64
	TokenVersion int
	ExpiresAt    time.Time
	UserAgent    string // what the browser calls itself
	TimeZone     string // what the browser says, not checked
}

// Authenticate returns the user of a session, or ErrLoginRequired if the session has ended.
func (a *App) Authenticate(ctx context.Context, s Session) (domain.User, error) {
	var used time.Time
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := activeUser(tx, s)
		if err != nil {
			return u, err
		}
		used, err = tx.SessionUsed(s.ID)
		return u, err
	})
	// shortcut: two devices in different zones that are used at once write on every change between them, note it per session if that ever slows things down
	if err == nil && s.TimeZone != u.TimeZone && validZone(s.TimeZone) {
		short, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
		if err := a.run(short, func(tx Tx) error { return tx.SetTimeZone(u.ID, s.TimeZone) }); err != nil {
			slog.Warn("cannot note the time zone", "error", err) // the next request tries again
		}
	}
	if err != nil || a.now().Sub(used) < usedInterval {
		return u, err
	}
	// Also lists sessions from before there was a list.
	short, cancel := context.WithTimeout(ctx, 500*time.Millisecond) // an import or a slow disk must not hold up reading
	defer cancel()
	if err := a.SaveSession(short, s); errors.Is(err, domain.ErrLoginRequired) {
		return domain.User{}, err
	} else if err != nil {
		slog.Warn("cannot note the use of a session", "error", err) // no reason to refuse the request
	}
	return u, nil
}

func activeUser(tx Tx, s Session) (domain.User, error) {
	u, err := tx.User(s.UserID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && u.TokenVersion != s.TokenVersion {
		return domain.User{}, domain.ErrLoginRequired
	} else if err != nil {
		return u, err
	}
	revoked, err := tx.SessionRevoked(s.ID)
	if err == nil && revoked {
		return domain.User{}, domain.ErrLoginRequired
	}
	return u, err
}

// Logout ends a single session, even if someone copied its token.
func (a *App) Logout(ctx context.Context, s Session) error {
	return a.run(ctx, func(tx Tx) error {
		if err := tx.DeleteExpiredSessions(a.now()); err != nil {
			return err
		}
		return tx.RevokeSession(s.ID, s.ExpiresAt)
	})
}

// ChangePassword returns the user with the new token version.
func (a *App) ChangePassword(ctx context.Context, actor Actor, current, next string) (domain.User, error) {
	confirmed, err := a.confirmPassword(ctx, actor, current)
	if err != nil {
		return confirmed, err
	}
	if err := domain.CheckPassword(next); err != nil {
		return confirmed, err
	}
	hash, err := a.hash(ctx, next)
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
	key := confirmKey(actor.UserID)
	if err := a.limiter.attempt(key, a.now()); err != nil {
		return domain.User{}, err
	}
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(actor.UserID) })
	if err != nil {
		return u, err
	}
	ok, err := a.matches(ctx, u.PasswordHash, password)
	if err != nil {
		return u, err
	}
	if !ok {
		return u, domain.ErrPassword
	}
	a.limiter.clear(key)
	return u, nil
}

// confirmKey is separate from logins, so that a stolen session cannot block those.
func confirmKey(userID int64) string { return fmt.Sprint("confirm ", userID) }

// unchanged reloads a user and fails if their password changed since it was confirmed.
func unchanged(tx Tx, confirmed domain.User) (domain.User, error) {
	u, err := tx.User(confirmed.ID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && u.TokenVersion != confirmed.TokenVersion {
		err = domain.ErrLoginRequired
	}
	return u, err
}

// savePassword also voids any open reset link and empties the list of sessions, which have all ended.
func savePassword(tx Tx, u domain.User, hash string) (domain.User, error) {
	u.SetPassword(hash)
	if err := tx.UpdateUser(u); err != nil {
		return u, err
	}
	if err := tx.DeleteSessionsOf(u.ID); err != nil {
		return u, err
	}
	return u, tx.DeleteReset(u.ID)
}

// ResetPassword also removes all passkeys and API tokens, so it locks out whoever took over the account.
func (a *App) ResetPassword(ctx context.Context, client, token, password string) (domain.User, error) {
	if err := domain.CheckPassword(password); err != nil {
		return domain.User{}, err
	}
	byToken := func(tx Tx) (domain.User, error) {
		u, err := tx.UserByReset(hashToken(token), a.now())
		if errors.Is(err, domain.ErrNotFound) {
			err = domain.ErrBadLink
		}
		return u, err
	}
	if _, err := view(ctx, a, byToken); err != nil { // before the slow hashing
		return domain.User{}, err
	}
	hash, err := a.hash(ctx, password)
	if err != nil {
		return domain.User{}, err
	}
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := byToken(tx)
		if err != nil {
			return u, err
		}
		if err := tx.DeletePasskeysOf(u.ID); err != nil {
			return u, err
		}
		if err := tx.DeleteAPITokensOf(u.ID); err != nil {
			return u, err
		}
		return savePassword(tx, u, hash)
	})
	if err == nil {
		a.limiter.clear(loginKey(client, u.Username))
		a.limiter.clear(confirmKey(u.ID))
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
