package app

import (
	"testing"
	"time"
)

func TestPendingEntriesEnd(t *testing.T) {
	t.Parallel() // slow with the race detector
	var p pending[int]
	now := time.Now()
	id := p.add(1, now)
	if _, ok := p.take(id, now.Add(passkeyTime)); ok {
		t.Error("taken after the time was up")
	}
	id = p.add(2, now)
	if v, ok := p.take(id, now); !ok || v != 2 {
		t.Errorf("got %d, %t", v, ok)
	}
	if _, ok := p.take(id, now); ok {
		t.Error("taken twice")
	}
	for i := range maxPending + 5 {
		id = p.add(i, now)
	}
	if _, ok := p.entries[id]; !ok || len(p.entries) != maxPending {
		t.Errorf("%d entries, newest kept: %t", len(p.entries), ok)
	}
}
