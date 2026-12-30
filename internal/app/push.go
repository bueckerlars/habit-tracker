package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"habit-tracker/internal/domain"
)

// Message is what a push notification is about. The service worker puts it into words.
type Message struct {
	Kind  string   `json:"kind"`  // "reminder", "nudge" or "test"
	Names []string `json:"names"` // of the habits, or of the person who nudges
	Path  string   `json:"path"`  // what a tap opens
}

const maxNames = 5 // a notification shows no more, and the encrypted text may only have 4 KB

// PushKey is what a browser needs to accept notifications from this server only.
func (a *App) PushKey() string { return a.push.Key() }

// Subscribe sends push notifications to the device of a session from now on.
func (a *App) Subscribe(ctx context.Context, s Session, p domain.Subscription) error {
	if err := p.Check(); err != nil {
		return err
	}
	return a.run(ctx, func(tx Tx) error {
		if _, err := activeUser(tx, s); err != nil { // may have been logged out a moment ago
			return err
		}
		if err := tx.SaveSubscription(s, p); err != nil {
			return err
		}
		all, err := tx.Subscriptions(s.UserID, a.now())
		if err != nil {
			return err
		}
		for _, old := range all[min(len(all), domain.MaxSubscriptions):] {
			if err := tx.DeleteSubscription(old.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *App) Unsubscribe(ctx context.Context, s Session) error {
	return a.run(ctx, func(tx Tx) error { return tx.DeleteSubscriptionOf(s.ID) })
}

// TestPush sends a notification to the device of a session and waits until it is on its way.
func (a *App) TestPush(ctx context.Context, s Session) error {
	if err := a.limiter.attempt(fmt.Sprint("push ", s.UserID), a.now()); err != nil {
		return err
	}
	all, err := a.subscriptions(ctx, s.UserID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(p domain.Subscription) bool { return p.SessionID == s.ID })
	if i < 0 || a.deliver(ctx, all[i], Message{Kind: "test", Path: "/settings/notifications"}) != nil {
		return domain.ErrPush
	}
	return nil
}

func (a *App) subscriptions(ctx context.Context, userID int64) ([]domain.Subscription, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Subscription, error) { return tx.Subscriptions(userID, a.now()) })
}

// notify sends a push notification to all devices of a user without waiting for it.
// Call it after the transaction.
func (a *App) notify(userID int64, m Message) {
	go func() {
		a.pushes <- struct{}{}
		defer func() { <-a.pushes }()
		// The request that caused it may be over. Devices that never answer must not hold up others for long.
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		all, err := a.subscriptions(ctx, userID)
		if err != nil {
			slog.Error("cannot load push subscriptions", "error", err)
			return
		}
		for _, p := range all {
			_ = a.deliver(ctx, p, m) // is logged
		}
	}()
}

func (a *App) deliver(ctx context.Context, p domain.Subscription, m Message) error {
	shown := m.Names[:min(len(m.Names), maxNames)]
	more := len(m.Names) - len(shown)
	m.Names = shown
	payload, err := json.Marshal(struct {
		Message
		More   int    `json:"more"` // names that are left out
		Locale string `json:"locale"`
	}{m, more, p.Locale})
	if err != nil {
		return err
	}
	err = a.push.Send(ctx, p, payload)
	if errors.Is(err, domain.ErrNotFound) { // switched off in the browser
		return errors.Join(err, a.run(ctx, func(tx Tx) error { return tx.DeleteSubscription(p.ID) }))
	}
	if err != nil {
		slog.Warn("push notification failed", "error", err)
	}
	return err
}

// validZone reports whether zone is an IANA name such as Europe/Berlin.
func validZone(zone string) bool {
	_, err := time.LoadLocation(zone)
	return err == nil && zone != "" && zone != "Local"
}

// inZone returns the time on the user's clock.
func inZone(now time.Time, zone string) time.Time {
	location, err := time.LoadLocation(zone)
	if err != nil {
		location = time.UTC
	}
	return now.In(location)
}
