package app

import (
	"context"
	"errors"

	"habit-tracker/internal/domain"
)

func (a *App) UpdateProfile(ctx context.Context, actor Actor, username, description string) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		if err := u.SetProfile(username, description); err != nil {
			return u, err
		}
		other, err := tx.UserByName(username)
		if err == nil && other.ID != u.ID {
			return u, domain.ErrUsernameTaken
		} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return u, err
		}
		return u, tx.UpdateUser(u)
	})
}

// FinishWelcome ends the guided start on all devices.
func (a *App) FinishWelcome(ctx context.Context, actor Actor) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		u.Welcomed = true
		return u, tx.UpdateUser(u)
	})
}

func (a *App) SetAvatar(ctx context.Context, actor Actor, image []byte) (domain.User, error) {
	if err := domain.CheckAvatar(image); err != nil {
		return domain.User{}, err
	}
	return a.changeAvatar(ctx, actor, hashToken(string(image))[:16], func(tx Tx) error { return tx.SaveAvatar(actor.UserID, image) })
}

func (a *App) RemoveAvatar(ctx context.Context, actor Actor) (domain.User, error) {
	return a.changeAvatar(ctx, actor, "", func(tx Tx) error { return tx.DeleteAvatar(actor.UserID) })
}

func (a *App) changeAvatar(ctx context.Context, actor Actor, avatar string, store func(Tx) error) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		u.Avatar = avatar
		if err := store(tx); err != nil {
			return u, err
		}
		return u, tx.UpdateUser(u)
	})
}

// Avatar returns the picture of the actor, of someone in a common group or, for admins, of anyone.
func (a *App) Avatar(ctx context.Context, actor Actor, userID int64) ([]byte, error) {
	return view(ctx, a, func(tx Tx) ([]byte, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return nil, err
		}
		if u.ID != userID && !u.IsAdmin {
			common, err := tx.ShareGroup(u.ID, userID)
			if err != nil {
				return nil, err
			}
			if !common {
				return nil, domain.ErrNotFound
			}
		}
		return tx.Avatar(userID)
	})
}
