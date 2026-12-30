package app

import (
	"strings"
	"sync"
	"time"
)

// loginLimiter allows 10 attempts per username until a login succeeds or 15
// minutes pass without one. The zero value is ready to use.
// shortcut: per username and in memory, so a stranger can lock someone out; add per-IP limits if that happens
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string]attempts
}

type attempts struct {
	count int
	until time.Time
}

// attempt counts before the password is checked, so parallel guesses cannot slip through.
func (l *loginLimiter) attempt(name string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.attempts == nil {
		l.attempts = map[string]attempts{}
	}
	for k, a := range l.attempts {
		if !now.Before(a.until) {
			delete(l.attempts, k)
		}
	}
	name = strings.ToLower(name)
	count := l.attempts[name].count
	if count >= 10 {
		return false
	}
	l.attempts[name] = attempts{count + 1, now.Add(15 * time.Minute)}
	return true
}

func (l *loginLimiter) clear(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, strings.ToLower(name))
}
