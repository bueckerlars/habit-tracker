package app

import (
	"context"

	"habit-tracker/internal/domain"
)

// JoinHabit makes the actor a participant of a group habit.
func (a *App) JoinHabit(ctx context.Context, actor Actor, id int64) error {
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

func (a *App) LeaveHabit(ctx context.Context, actor Actor, id int64) error {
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
func addParticipant(tx Tx, actor Actor, habitID int64) error {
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
// notes, if any, move to a personal, archived copy, and so do their breaks for this habit.
func detach(tx Tx, actor Actor, h domain.Habit, userID int64) error {
	entries, err := tx.Entries(h.ID, userID)
	if err != nil {
		return err
	}
	notes, err := tx.Notes(h.ID, userID)
	if err != nil {
		return err
	}
	if len(entries)+len(notes) > 0 {
		if err := moveToPersonalCopy(tx, actor, h, userID); err != nil {
			return err
		}
	}
	if err := tx.RemoveBreaks(h.ID, userID); err != nil {
		return err
	}
	return tx.RemoveParticipant(h.ID, userID)
}

func moveToPersonalCopy(tx Tx, actor Actor, original domain.Habit, userID int64) error {
	personal := original
	personal.Group = nil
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
	if personal.Archived {
		return nil
	}
	return archive(tx, actor, personal)
}
