package app

import (
	"fmt"
	"testing"
	"time"
)

func TestLimiterStaysSmall(t *testing.T) {
	var l limiter
	now := time.Now()
	for i := range maxLimited + 500 {
		if err := l.attempt(fmt.Sprint(i), now); err != nil {
			t.Fatal(err)
		}
	}
	if len(l.attempts) > maxLimited {
		t.Errorf("%d keys, want at most %d", len(l.attempts), maxLimited)
	}
	if err := l.attempt("later", now.Add(attemptWindow)); err != nil || len(l.attempts) != 1 {
		t.Errorf("%d keys after all others expired, error %v", len(l.attempts), err)
	}
}
