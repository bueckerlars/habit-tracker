package app

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"slices"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func (a *App) APITokens(ctx context.Context, actor Actor) ([]domain.APIToken, error) {
	return view(ctx, a, func(tx Tx) ([]domain.APIToken, error) { return tx.APITokensOf(actor.UserID) })
}

// CreateAPIToken checks the password, because a token is a lasting way into the
// account. The returned token cannot be shown again.
func (a *App) CreateAPIToken(ctx context.Context, actor Actor, name string, canLog bool, password string) (string, error) {
	t := domain.APIToken{UserID: actor.UserID, Name: name, CanLog: canLog, CreatedAt: a.now().Unix()}
	if err := t.Normalize(); err != nil {
		return "", err
	}
	confirmed, err := a.confirmPassword(ctx, actor, password)
	if err != nil {
		return "", err
	}
	token := "ht_" + rand.Text() + rand.Text() // each has at least 128 random bits
	return token, a.run(ctx, func(tx Tx) error {
		if _, err := unchanged(tx, confirmed); err != nil {
			return err
		}
		existing, err := tx.APITokensOf(actor.UserID)
		if err != nil {
			return err
		}
		if len(existing) >= domain.MaxAPITokens {
			return domain.ErrTooManyAPITokens
		}
		return tx.AddAPIToken(t, hashToken(token))
	})
}

func (a *App) RevokeAPIToken(ctx context.Context, actor Actor, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		own, err := tx.APITokensOf(actor.UserID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(own, func(t domain.APIToken) bool { return t.ID == id }) {
			return domain.ErrNotFound
		}
		return tx.DeleteAPIToken(id)
	})
}

// AuthenticateAPIToken returns the owner of a token with the date on the device
// they used last. A token that only reads is refused if the use case logs something.
func (a *App) AuthenticateAPIToken(ctx context.Context, token string, logs bool) (Actor, error) {
	var t domain.APIToken
	u, err := view(ctx, a, func(tx Tx) (u domain.User, err error) {
		if t, err = tx.APITokenByHash(hashToken(token)); err != nil {
			return
		}
		return tx.User(t.UserID)
	})
	if errors.Is(err, domain.ErrNotFound) {
		return Actor{}, domain.ErrInvalidToken
	} else if err != nil {
		return Actor{}, err
	}
	if logs && !t.CanLog {
		return Actor{}, domain.ErrReadOnlyToken
	}
	if now := a.now(); now.Sub(time.Unix(t.LastUsed, 0)) >= usedInterval {
		short, cancel := context.WithTimeout(ctx, 500*time.Millisecond) // as in Authenticate
		defer cancel()
		if err := a.run(short, func(tx Tx) error { return tx.SetAPITokenUsed(t.ID, now) }); err != nil {
			slog.Warn("cannot note the use of an API token", "error", err) // no reason to refuse the request
		}
	}
	return Actor{UserID: u.ID, Today: inZone(a.now(), u.TimeZone).Format(streak.DayFormat)}, nil
}

// ActiveHabit returns the actor's own progress for the rolling year. Archived habits are not found.
func (a *App) ActiveHabit(ctx context.Context, actor Actor, id string) (Progress, error) {
	return view(ctx, a, func(tx Tx) (Progress, error) {
		p, err := ownProgress(tx, actor, id, false)
		if err == nil && p.Archived {
			return Progress{}, domain.ErrNotFound
		}
		return p, err
	})
}

// AddToDay adds an amount to what is logged for a day and never goes below 0.
// Without a day it is today, without an amount one step.
func (a *App) AddToDay(ctx context.Context, actor Actor, id string, day string, amount *int) (Progress, error) {
	return query(ctx, a, func(tx Tx) (p Progress, err error) {
		h, err := viewHabit(tx, actor, id) // before anything else, so that errors tell nothing about habits of others
		if err != nil {
			return
		}
		if amount == nil {
			amount = &h.Step
		}
		if *amount < -domain.MaxCount || *amount > domain.MaxCount { // also keeps the sum from overflowing
			return p, domain.ErrInvalid
		}
		day = cmp.Or(day, actor.Today)
		count, err := tx.EntryCount(domain.EntryID{HabitID: id, UserID: actor.UserID, Day: day})
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return
		}
		return a.setDay(tx, actor, id, day, max(0, count+*amount), false, 0)
	})
}
