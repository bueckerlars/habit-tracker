package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"time"

	"habit-tracker/internal/domain"
)

// App offers all use cases to the driving adapters.
type App struct {
	store     Store
	hasher    Hasher
	verifier  PasskeyVerifier
	push      Push
	now       func() time.Time
	limiter   limiter
	hashing   slots // password hashing must leave processors for everything else
	transfers slots // whole histories need much memory
	pushes    slots // notifications on their way
	dummyHash string
	days      dayChanges
	stopping  chan struct{}

	registrations pending[registration]
	logins        pending[FinishLogin]
}

func New(store Store, hasher Hasher, verifier PasskeyVerifier, push Push, now func() time.Time) (*App, error) {
	dummyHash, err := hasher.Hash("dummy password")
	return &App{store: store, hasher: hasher, verifier: verifier, push: push, now: now, dummyHash: dummyHash, stopping: make(chan struct{}), hashing: make(slots, max(1, runtime.GOMAXPROCS(0)/2)), transfers: make(slots, 1), pushes: make(slots, 20)}, err
}

// Actor is the signed-in user of a use case and the day that counts for them.
type Actor struct {
	UserID int64
	Today  string
}

// run executes a use case without a result in a transaction.
func (a *App) run(ctx context.Context, work func(Tx) error) error { return a.store.InTx(ctx, work) }

// query executes a use case with a result in a transaction.
func query[T any](ctx context.Context, a *App, work func(Tx) (T, error)) (result T, err error) {
	err = a.store.InTx(ctx, func(tx Tx) error {
		result, err = work(tx)
		return err
	})
	return
}

// view executes a use case that only reads.
func view[T any](ctx context.Context, a *App, work func(Tx) (T, error)) (result T, err error) {
	err = a.store.InReadTx(ctx, func(tx Tx) error {
		result, err = work(tx)
		return err
	})
	return
}

func requireAdmin(tx Tx, actor Actor) error {
	u, err := tx.User(actor.UserID)
	if err == nil && !u.IsAdmin {
		err = domain.ErrForbidden
	}
	return err
}

// newToken returns a random token and the hash to store. Random tokens need no slow hash.
func newToken() (token, hash string) {
	token = rand.Text()
	return token, hashToken(token)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
