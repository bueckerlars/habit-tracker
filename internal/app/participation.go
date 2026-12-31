package app

import (
	"context"
	"errors"
	"slices"
	"strings"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// JoinHabit makes the actor a participant of a group habit.
func (a *App) JoinHabit(ctx context.Context, actor Actor, id string) error {
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if v.Group == nil || v.Archived {
			return domain.ErrForbidden
		}
		if v.Joined {
			return nil
		}
		return addParticipant(tx, actor, v.ID)
	})
}

// PreviousHabit is a personal habit whose history can move into a group habit.
type PreviousHabit struct {
	domain.Habit
	Days    int  // with an entry
	Differs bool // the unit is another one, or on some of these days the group habit had another schedule or target
}

// previousHabits finds the copies the actor kept when leaving a group habit. Those
// from before 0.6 or from an import are only known by their name. own are all habits of the actor.
func previousHabits(tx Tx, actor Actor, own []domain.Habit, h domain.Habit) (out []PreviousHabit, err error) {
	for _, p := range own {
		if p.Group != nil || p.Rule.Quit() != h.Rule.Quit() || p.OriginID != h.ID && !strings.EqualFold(p.Name, h.Name) {
			continue
		}
		entries, err := tx.Entries(p.ID, actor.UserID)
		if err != nil {
			return nil, err
		}
		before, err := tx.Rules(p.ID)
		if err != nil {
			return nil, err
		}
		after, err := tx.Rules(h.ID)
		if err != nil {
			return nil, err
		}
		differs := len(entries) > 0 && p.Unit != h.Unit
		for day := range entries {
			a, b := streak.RuleOn(before, day), streak.RuleOn(after, day)
			a.From, b.From = "", ""
			differs = differs || a != b
		}
		out = append(out, PreviousHabit{p, len(entries), differs})
	}
	return
}

// RejoinHabit makes the actor a participant of a group habit and moves the history
// of a personal habit into it. The personal one is gone afterwards.
func (a *App) RejoinHabit(ctx context.Context, actor Actor, id, previousID string) error {
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if v.Group == nil || v.Archived || v.Joined {
			return domain.ErrForbidden
		}
		own, err := habitsWithArchive(tx, actor.UserID)
		if err != nil {
			return err
		}
		previous, err := previousHabits(tx, actor, own, v.Habit)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(previous, func(p PreviousHabit) bool { return p.ID == previousID }) {
			return domain.ErrNotFound
		}
		return moveIntoGroup(tx, actor, previousID, v.ID)
	})
}

func moveIntoGroup(tx Tx, actor Actor, fromID, toID string) error {
	from, err := tx.Participant(fromID, actor.UserID)
	if err != nil {
		return err
	}
	entries, err := tx.Entries(fromID, actor.UserID)
	if err != nil {
		return err
	}
	notes, err := tx.Notes(fromID, actor.UserID)
	if err != nil {
		return err
	}
	if err := addParticipant(tx, actor, toID); err != nil {
		return err
	}
	to, err := tx.Participant(toID, actor.UserID)
	if err != nil {
		return err
	}
	to.Place = from.Place
	to.JoinedOn = min(to.JoinedOn, from.JoinedOn)
	for day := range entries {
		to.JoinedOn = min(to.JoinedOn, day) // personal habits take entries from before they were created
	}
	// The days of a habit to quit count as clean from the first day on, so a note from before must not add any.
	// shortcut: taking back a relapse from before the habit was created keeps that day as the first one, store the start separately if that matters
	if rules, err := tx.Rules(toID); err != nil {
		return err
	} else if !rules[0].Quit() {
		for day := range notes {
			to.JoinedOn = min(to.JoinedOn, day)
		}
	}
	if err := tx.SaveParticipant(toID, to); err != nil {
		return err
	}
	if err := pausesToBreaks(tx, actor, fromID, toID); err != nil {
		return err
	}
	if err := tx.MoveEntries(fromID, toID, actor.UserID); err != nil {
		return err
	}
	if err := tx.MoveBreaks(fromID, toID, actor.UserID); err != nil {
		return err
	}
	if err := tx.MoveReminder(fromID, toID, actor.UserID); err != nil {
		return err
	}
	return tx.DeleteHabit(fromID)
}

// pausesToBreaks keeps the time in which the personal habit was archived from
// counting as missed. The group habit was not archived then, so it becomes a break.
func pausesToBreaks(tx Tx, actor Actor, fromID, toID string) error {
	pauses, err := tx.Pauses(fromID)
	if err != nil {
		return err
	}
	shared, err := tx.Pauses(toID)
	if err != nil {
		return err
	}
	breaks, err := tx.Breaks(actor.UserID)
	if err != nil {
		return err
	}
	count := len(breaks)
	for _, p := range pauses {
		if slices.Contains(shared, p) {
			continue
		}
		if p.End == "" {
			p.End = actor.Today
		}
		if p.Start >= p.End {
			continue // left and joined on the same day
		}
		if count++; count > domain.MaxBreaks {
			return domain.ErrTooManyBreaks
		}
		if err := tx.AddBreak(actor.UserID, domain.Break{HabitID: toID, Pause: streak.Pause{Start: p.Start, End: p.End}}); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) LeaveHabit(ctx context.Context, actor Actor, id string) error {
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if v.Group == nil || !v.Joined {
			return domain.ErrForbidden
		}
		return detach(tx, actor, v.Habit, actor.UserID)
	})
}

// addParticipant puts the habit at the end of the actor's list.
func addParticipant(tx Tx, actor Actor, habitID string) error {
	last, err := tx.LastPosition(actor.UserID)
	if err != nil {
		return err
	}
	return tx.SaveParticipant(habitID, domain.Participant{UserID: actor.UserID, JoinedOn: actor.Today, Position: last + 1})
}

func deleteGroupHabit(tx Tx, actor Actor, h domain.Habit) error {
	participants, err := tx.Participants(h.ID)
	if err != nil {
		return err
	}
	for _, p := range participants {
		if err := detach(tx, actor, h, p.UserID); err != nil {
			return err
		}
	}
	return tx.DeleteHabit(h.ID)
}

// detach ends someone's participation in a group habit. Their entries and
// notes, if any, move to a personal, archived copy, and so do their breaks and reminder for this habit.
func detach(tx Tx, actor Actor, h domain.Habit, userID int64) error {
	entries, err := tx.Entries(h.ID, userID)
	if err != nil {
		return err
	}
	notes, err := tx.Notes(h.ID, userID)
	if err != nil {
		return err
	}
	keep := len(entries)+len(notes) > 0
	if h.Rule.Quit() && !keep { // days without an entry are a history too
		p, err := tx.Participant(h.ID, userID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		keep = err == nil && p.JoinedOn < actor.Today
	}
	if keep {
		if err := moveToPersonalCopy(tx, actor, h, userID); err != nil {
			return err
		}
	}
	if err := tx.RemoveBreaks(h.ID, userID); err != nil {
		return err
	}
	if err := tx.RemoveReminder(h.ID, userID); err != nil {
		return err
	}
	return tx.RemoveParticipant(h.ID, userID)
}

func moveToPersonalCopy(tx Tx, actor Actor, original domain.Habit, userID int64) error {
	personal := original
	personal.Group, personal.OriginID = nil, original.ID
	id, err := tx.AddHabit(personal)
	if err != nil {
		return err
	}
	personal.ID = id
	rules, err := tx.Rules(original.ID)
	if err != nil {
		return err
	}
	if err := tx.SetRules(id, rules); err != nil {
		return err
	}
	pauses, err := tx.Pauses(original.ID)
	if err != nil {
		return err
	}
	for _, p := range pauses {
		if err := tx.SavePause(id, p); err != nil {
			return err
		}
	}
	participant, err := tx.Participant(original.ID, userID)
	if err != nil {
		return err
	}
	if err := tx.SaveParticipant(id, participant); err != nil {
		return err
	}
	if err := tx.MoveEntries(original.ID, id, userID); err != nil {
		return err
	}
	if err := tx.MoveBreaks(original.ID, id, userID); err != nil {
		return err
	}
	if err := tx.MoveReminder(original.ID, id, userID); err != nil {
		return err
	}
	if personal.Archived {
		return nil
	}
	return archive(tx, actor, personal)
}
