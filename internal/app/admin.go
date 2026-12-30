package app

import (
	"context"

	"habit-tracker/internal/domain"
)

// AdminOverview is everything an admin sees. It contains no habits.
type AdminOverview struct {
	Registration domain.RegistrationMode
	Users        []domain.User
	Invites      []domain.Invite
}

func (a *App) AdminOverview(ctx context.Context, actor Actor) (AdminOverview, error) {
	return query(ctx, a, func(tx Tx) (o AdminOverview, err error) {
		if err = requireAdmin(tx, actor); err != nil {
			return
		}
		if o.Registration, err = tx.RegistrationMode(); err != nil {
			return
		}
		if o.Users, err = tx.AllUsers(); err != nil {
			return
		}
		o.Invites, err = tx.Invites(a.now())
		return
	})
}

// asAdmin runs work in a transaction if the actor is an admin.
func (a *App) asAdmin(ctx context.Context, actor Actor, work func(Tx) error) error {
	return a.run(ctx, func(tx Tx) error {
		if err := requireAdmin(tx, actor); err != nil {
			return err
		}
		return work(tx)
	})
}

func (a *App) SetRegistrationMode(ctx context.Context, actor Actor, mode domain.RegistrationMode) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		if err := mode.Check(); err != nil {
			return err
		}
		return tx.SetRegistrationMode(mode)
	})
}

// CreateInvite returns a one-time token and cleans up expired invites.
func (a *App) CreateInvite(ctx context.Context, actor Actor) (string, error) {
	token, hash := newToken()
	return token, a.asAdmin(ctx, actor, func(tx Tx) error {
		if err := tx.DeleteExpiredInvites(a.now()); err != nil {
			return err
		}
		return tx.AddInvite(hash, a.now().Add(inviteTime))
	})
}

func (a *App) DeleteInvite(ctx context.Context, actor Actor, id int64) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error { return tx.DeleteInvite(id) })
}

// CreateReset returns a one-time token for a new password. It replaces any earlier one.
func (a *App) CreateReset(ctx context.Context, actor Actor, userID int64) (string, error) {
	token, hash := newToken()
	return token, a.asAdmin(ctx, actor, func(tx Tx) error {
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		return tx.SaveReset(u.ID, hash, a.now().Add(resetTime))
	})
}

func (a *App) SetAdmin(ctx context.Context, actor Actor, userID int64, admin bool) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		if !admin {
			if err := keepAnAdmin(tx, u); err != nil {
				return err
			}
		}
		u.IsAdmin = admin
		return tx.UpdateUser(u)
	})
}

func (a *App) DeleteUser(ctx context.Context, actor Actor, userID int64) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		return deleteUser(tx, u)
	})
}
