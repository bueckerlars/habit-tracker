package app

import (
	"context"
	"slices"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// Breaks returns all breaks of the actor, the latest first.
func (a *App) Breaks(ctx context.Context, actor Actor) ([]domain.Break, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Break, error) { return tx.Breaks(actor.UserID) })
}

// AddBreak pauses one habit of the actor, or all of them if habitID is empty. until is the last day and can be empty.
func (a *App) AddBreak(ctx context.Context, actor Actor, habitID string, from, until string) error {
	return a.run(ctx, func(tx Tx) error {
		if habitID != "" {
			v, err := viewHabit(tx, actor, habitID)
			if err != nil {
				return err
			}
			if !v.Joined || v.Archived || v.Rule.Quit() {
				return domain.ErrForbidden
			}
		}
		b, err := domain.NewBreak(habitID, from, until, actor.Today)
		if err != nil {
			return err
		}
		breaks, err := tx.Breaks(actor.UserID)
		if err != nil {
			return err
		}
		if len(breaks) >= domain.MaxBreaks {
			return domain.ErrTooManyBreaks
		}
		return tx.AddBreak(actor.UserID, b)
	})
}

// DeleteBreak removes a break as if it had never been taken.
func (a *App) DeleteBreak(ctx context.Context, actor Actor, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		if _, err := ownBreak(tx, actor, id); err != nil {
			return err
		}
		return tx.DeleteBreak(id)
	})
}

// EndBreak makes habits due again from today and keeps the days before. It only changes a running break.
func (a *App) EndBreak(ctx context.Context, actor Actor, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		b, err := ownBreak(tx, actor, id)
		if err != nil || !b.Covers(actor.Today) {
			return err
		}
		if b.Start == actor.Today {
			return tx.DeleteBreak(id) // no day is left
		}
		b.End = actor.Today
		return tx.UpdateBreak(b)
	})
}

func ownBreak(tx Tx, actor Actor, id int64) (domain.Break, error) {
	breaks, err := tx.Breaks(actor.UserID)
	if err != nil {
		return domain.Break{}, err
	}
	for _, b := range breaks {
		if b.ID == id {
			return b, nil
		}
	}
	return domain.Break{}, domain.ErrNotFound
}

// habitBreaks returns the breaks of a participant that apply to a habit, and the
// part of them that everyone who sees the habit may know: nothing after today and
// nothing from before joining a group habit.
// A habit to quit has no breaks, only the time in the archive: archived, or a break
// for this habit that pausesToBreaks made of it. Both are visible, because they are not clean days.
func habitBreaks(tx Tx, actor Actor, h domain.Habit, p domain.Participant, archived []streak.Pause) (all, visible []streak.Pause, err error) {
	breaks, err := tx.Breaks(p.UserID)
	tomorrow := streak.AddDays(actor.Today, 1)
	if h.Rule.Quit() {
		breaks = slices.DeleteFunc(breaks, func(b domain.Break) bool { return b.HabitID == "" })
		for _, pause := range archived {
			breaks = append(breaks, domain.Break{HabitID: h.ID, Pause: pause})
		}
	}
	for _, b := range breaks {
		if b.HabitID != "" && b.HabitID != h.ID {
			continue
		}
		all = append(all, b.Pause)
		v := b.Pause
		if v.End == "" || v.End > tomorrow {
			v.End = tomorrow
		}
		if h.Group != nil {
			v.Start = max(v.Start, p.JoinedOn)
		}
		if v.Start < v.End {
			visible = append(visible, v)
		}
	}
	return
}
