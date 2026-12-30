package app

import (
	"context"

	"habit-tracker/internal/domain"
)

// Entry is one logged day with everything attached to it.
type Entry struct {
	Count     int
	Reactions []domain.Reaction
}

// visibleEntry returns the habit and count of an entry the actor may see: their
// own, one in a group habit, or one in a habit shared with a group they are in.
// Whoever sees an entry sees everything attached to it.
func visibleEntry(tx Tx, actor Actor, e domain.EntryID) (h domain.Habit, count int, err error) {
	if h, err = tx.Habit(e.HabitID); err != nil {
		return
	}
	if e.UserID != actor.UserID {
		if err = requireVisible(tx, actor, h); err != nil {
			return
		}
	}
	count, err = tx.EntryCount(e)
	return
}

// requireVisible hides a habit's entries from everyone they are not shared with.
func requireVisible(tx Tx, actor Actor, h domain.Habit) error {
	if h.Group != nil {
		return requireMember(tx, h.Group.ID, actor.UserID)
	}
	if h.Archived {
		return domain.ErrNotFound
	}
	groups, err := tx.Shares(h.ID)
	if err != nil {
		return err
	}
	for _, g := range groups {
		if member, err := tx.IsMember(g, actor.UserID); err != nil || member {
			return err
		}
	}
	return domain.ErrNotFound
}

func (a *App) Entry(ctx context.Context, actor Actor, id domain.EntryID) (Entry, error) {
	return query(ctx, a, func(tx Tx) (e Entry, err error) {
		if _, e.Count, err = visibleEntry(tx, actor, id); err != nil {
			return
		}
		e.Reactions, err = tx.Reactions(id)
		return
	})
}

// React adds or removes one of the actor's reactions. Archived habits accept no new ones.
func (a *App) React(ctx context.Context, actor Actor, id domain.EntryID, emoji string, on bool) error {
	return a.run(ctx, func(tx Tx) error {
		if err := domain.CheckReaction(emoji); err != nil {
			return err
		}
		h, _, err := visibleEntry(tx, actor, id)
		if err != nil {
			return err
		}
		if !on {
			return tx.RemoveReaction(id, actor.UserID, emoji)
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		return tx.AddReaction(id, actor.UserID, emoji)
	})
}

// requireUnused protects what others attached to an entry from being deleted by accident.
func requireUnused(tx Tx, id domain.EntryID) error {
	reactions, err := tx.Reactions(id)
	if err == nil && len(reactions) > 0 {
		err = domain.ErrEntryInUse
	}
	return err
}
