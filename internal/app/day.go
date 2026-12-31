package app

import (
	"context"
	"sync"
	"time"

	"habit-tracker/internal/domain"
)

// dayWait must stay below the write timeout of the server and the usual 60 seconds of proxies.
const dayWait = 50 * time.Second

// EndDay starts the next day for the actor, on all their devices, before the night is over.
func (a *App) EndDay(ctx context.Context, actor Actor, day string) (domain.User, error) {
	return a.changeDay(ctx, actor, func(u *domain.User) error { return u.EndDay(day, inZone(a.now(), u.TimeZone)) })
}

// ReopenDay takes EndDay back.
func (a *App) ReopenDay(ctx context.Context, actor Actor) (domain.User, error) {
	return a.changeDay(ctx, actor, func(u *domain.User) error {
		u.EndedDay = ""
		return nil
	})
}

func (a *App) changeDay(ctx context.Context, actor Actor, change func(*domain.User) error) (domain.User, error) {
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		if err := change(&u); err != nil {
			return u, err
		}
		return u, tx.UpdateUser(u)
	})
	if err == nil {
		a.days.changed(actor.UserID)
	}
	return u, err
}

// WaitForDay returns the day the actor ended last, once it is another one than known or after a while.
func (a *App) WaitForDay(ctx context.Context, actor Actor, known string) (string, error) {
	changed := a.days.next(actor.UserID) // before reading, so that no change gets lost in between
	ended := func() (string, error) {
		u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(actor.UserID) })
		return u.EndedDay, err
	}
	if day, err := ended(); err != nil || day != known {
		return day, err
	}
	select {
	case <-changed:
	case <-a.stopping:
	case <-time.After(dayWait):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return ended()
}

// Stop answers everyone in WaitForDay, so that the server can shut down. It must be called only once.
func (a *App) Stop() { close(a.stopping) }

// dayChanges tells waiting requests that a user ended or reopened a day.
type dayChanges struct {
	mu      sync.Mutex
	waiting map[int64]chan struct{} // closed with the next change
}

func (d *dayChanges) next(userID int64) <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.waiting == nil {
		d.waiting = map[int64]chan struct{}{}
	}
	if d.waiting[userID] == nil {
		d.waiting[userID] = make(chan struct{})
	}
	return d.waiting[userID]
}

func (d *dayChanges) changed(userID int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c := d.waiting[userID]; c != nil {
		close(c)
		delete(d.waiting, userID)
	}
}
