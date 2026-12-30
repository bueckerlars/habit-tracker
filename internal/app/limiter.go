package app

import (
	"context"
	"sync"
	"time"

	"habit-tracker/internal/domain"
)

const (
	maxAttempts   = 10
	attemptWindow = 15 * time.Minute
	maxLimited    = 10_000 // keys to remember, so that strangers cannot fill up the memory
)

// limiter allows 10 attempts per key until one succeeds or 15 minutes pass
// without one. The zero value is ready to use.
// shortcut: in memory, so a restart forgets everything; store it if the app ever runs on several servers
type limiter struct {
	mu       sync.Mutex
	attempts map[string]attempts
}

type attempts struct {
	count int
	until time.Time
}

// attempt counts before the password is checked, so parallel guesses cannot slip through.
func (l *limiter) attempt(key string, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.attempts == nil {
		l.attempts = map[string]attempts{}
	}
	a, known := l.attempts[key]
	if !now.Before(a.until) {
		a.count = 0
	}
	if a.count >= maxAttempts {
		return domain.ErrTooManyAttempts
	}
	if !known && len(l.attempts) >= maxLimited {
		l.makeRoom(now)
	}
	l.attempts[key] = attempts{a.count + 1, now.Add(attemptWindow)}
	return nil
}

// makeRoom drops expired keys, or any one if there are none.
func (l *limiter) makeRoom(now time.Time) {
	for k, a := range l.attempts {
		if !now.Before(a.until) {
			delete(l.attempts, k)
		}
	}
	for k := range l.attempts {
		if len(l.attempts) < maxLimited {
			return
		}
		delete(l.attempts, k)
	}
}

func (l *limiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// slots limits how much of the server slow work can take at once.
type slots chan struct{}

// do runs work, or fails if no slot gets free in time.
func (s slots) do(ctx context.Context, work func()) error {
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	select {
	case s <- struct{}{}:
		defer func() { <-s }()
		work()
		return nil
	case <-timeout.C:
		return domain.ErrBusy
	case <-ctx.Done():
		return ctx.Err()
	}
}
