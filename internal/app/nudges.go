package app

import (
	"context"
	"errors"

	"habit-tracker/internal/domain"
)

// isOpen reports whether something is left to do today.
func (p Progress) isOpen() bool { return p.Due && !p.DoneToday && !p.Archived }

// nudgeState reports whether someone accepts nudges and whether the actor already nudged them today.
// Today is the actor's date, as everywhere on the group page. A later day counts
// too, so that flying west does not allow a second nudge.
func nudgeState(tx Tx, actor Actor, userID int64) (accepts, nudged bool, err error) {
	u, err := tx.User(userID)
	if err != nil || u.NudgesOff {
		return
	}
	last, err := tx.LastNudge(actor.UserID, userID)
	return true, last >= actor.Today, err
}

// Nudge reminds a member of a group of a habit the group can see and that is still
// open. It does nothing if the actor already nudged them today, in whichever group.
func (a *App) Nudge(ctx context.Context, actor Actor, groupID, userID int64) error {
	sender, err := query(ctx, a, func(tx Tx) (sender string, err error) {
		if _, err = memberGroup(tx, actor, groupID); err != nil {
			return
		}
		if err = requireMember(tx, groupID, userID); err != nil {
			return
		}
		if userID == actor.UserID {
			return "", domain.ErrForbidden
		}
		accepts, nudged, err := nudgeState(tx, actor, userID)
		if err != nil || nudged {
			return
		}
		open, err := hasOpenHabit(tx, actor, groupID, userID)
		if err != nil {
			return
		}
		if !accepts || !open {
			return "", domain.ErrCannotNudge // the same for both, so that nobody learns why
		}
		u, err := tx.User(actor.UserID)
		if err != nil {
			return
		}
		return u.Username, tx.SaveNudge(actor.UserID, userID, actor.Today, a.now())
	})
	if err == nil && sender != "" {
		a.notify(userID, Message{Kind: "nudge", Names: []string{sender}, Path: "/"})
	}
	return err
}

func hasOpenHabit(tx Tx, actor Actor, groupID, userID int64) (bool, error) {
	habits, err := tx.HabitsOfGroup(groupID)
	if err != nil {
		return false, err
	}
	shared, err := tx.SharedHabits(groupID, userID)
	if err != nil {
		return false, err
	}
	for _, h := range append(habits, shared...) {
		p, err := loadProgress(tx, actor, HabitView{Habit: h}, userID, false)
		if errors.Is(err, domain.ErrNotFound) {
			continue // has not joined this habit
		}
		if err != nil || p.isOpen() {
			return err == nil, err
		}
	}
	return false, nil
}

// SetNudges turns nudges from others on or off. Those already received stay in the news.
func (a *App) SetNudges(ctx context.Context, actor Actor, off bool) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		u.NudgesOff = off
		return u, tx.UpdateUser(u)
	})
}
