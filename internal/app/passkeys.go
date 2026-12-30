package app

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"
	"time"

	"habit-tracker/internal/domain"
)

const (
	passkeyTime = 5 * time.Minute
	maxPending  = 10_000
)

// PasskeyRequest is what the browser needs to create or use a passkey. Its
// answer must come back with the same ID.
type PasskeyRequest struct {
	ID      string
	Options any
}

// pending holds what waits for the answer of a browser. Each entry can be taken
// once, within passkeyTime. The zero value is ready to use.
// shortcut: in memory, so a restart ends open requests; move to the database if several servers share one
type pending[T any] struct {
	mu      sync.Mutex
	entries map[string]pendingEntry[T]
}

type pendingEntry[T any] struct {
	value T
	until time.Time
}

func (p *pending[T]) add(value T, now time.Time) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.entries == nil {
		p.entries = map[string]pendingEntry[T]{}
	}
	for id, e := range p.entries {
		if !now.Before(e.until) {
			delete(p.entries, id)
		}
	}
	for id := range p.entries { // strangers can start logins, but must not fill the memory
		if len(p.entries) < maxPending {
			break
		}
		delete(p.entries, id)
	}
	id := rand.Text()
	p.entries[id] = pendingEntry[T]{value, now.Add(passkeyTime)}
	return id
}

func (p *pending[T]) take(id string, now time.Time) (T, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.entries[id]
	delete(p.entries, id)
	return e.value, ok && now.Before(e.until)
}

// registration is a passkey that the browser is creating.
type registration struct {
	user   domain.User // as of when they confirmed their password
	name   string
	finish FinishRegistration
}

func (a *App) Passkeys(ctx context.Context, actor Actor) ([]domain.Passkey, error) {
	return query(ctx, a, func(tx Tx) ([]domain.Passkey, error) { return tx.PasskeysOf(actor.UserID) })
}

// StartPasskeyRegistration checks the password, because a passkey is a lasting way into the account.
func (a *App) StartPasskeyRegistration(ctx context.Context, actor Actor, origin, name, password string) (r PasskeyRequest, err error) {
	var passkey domain.Passkey
	if err = passkey.Rename(name); err != nil {
		return
	}
	confirmed, err := a.confirmPassword(ctx, actor, password)
	if err != nil {
		return
	}
	existing, err := a.Passkeys(ctx, actor)
	if err != nil {
		return
	}
	if len(existing) >= domain.MaxPasskeys {
		return r, domain.ErrTooManyPasskeys
	}
	options, finish, err := a.verifier.Register(origin, confirmed, existing)
	if err != nil {
		return
	}
	return PasskeyRequest{a.registrations.add(registration{confirmed, passkey.Name, finish}, a.now()), options}, nil
}

func (a *App) FinishPasskeyRegistration(ctx context.Context, actor Actor, requestID string, answer []byte) error {
	r, ok := a.registrations.take(requestID, a.now())
	if !ok || r.user.ID != actor.UserID {
		return domain.ErrPasskey
	}
	passkey, err := r.finish(answer)
	if err != nil {
		return err
	}
	passkey.UserID, passkey.Name, passkey.CreatedAt = r.user.ID, r.name, a.now().Unix()
	return a.run(ctx, func(tx Tx) error {
		if _, err := unchanged(tx, r.user); err != nil {
			return err
		}
		existing, err := tx.PasskeysOf(r.user.ID)
		if err != nil {
			return err
		}
		if len(existing) >= domain.MaxPasskeys { // others may have been added in the meantime
			return domain.ErrTooManyPasskeys
		}
		return tx.AddPasskey(passkey)
	})
}

func (a *App) DeletePasskey(ctx context.Context, actor Actor, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		own, err := tx.PasskeysOf(actor.UserID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(own, func(p domain.Passkey) bool { return p.ID == id }) {
			return domain.ErrNotFound
		}
		return tx.DeletePasskey(id)
	})
}

func (a *App) StartPasskeyLogin(origin string) (PasskeyRequest, error) {
	options, finish, err := a.verifier.Login(origin)
	if err != nil {
		return PasskeyRequest{}, err
	}
	return PasskeyRequest{a.logins.add(finish, a.now()), options}, nil
}

// FinishPasskeyLogin ignores the login limiter: passkeys cannot be guessed, and
// they still work for someone whose username a stranger has locked.
func (a *App) FinishPasskeyLogin(ctx context.Context, requestID string, answer []byte) (domain.User, error) {
	finish, ok := a.logins.take(requestID, a.now())
	if !ok {
		return domain.User{}, domain.ErrPasskey
	}
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		passkey, err := finish(answer, tx.PasskeyByCredential)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.User{}, domain.ErrPasskey
		} else if err != nil {
			return domain.User{}, err
		}
		if err := tx.UpdatePasskey(passkey); err != nil {
			return domain.User{}, err
		}
		return tx.User(passkey.UserID)
	})
}
