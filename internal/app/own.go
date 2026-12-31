package app

import (
	"context"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// SetOwn sets the actor's own target from today on and their own amounts for a group habit.
// A target or step of 0 goes back to those of the group. unit is the one they were entered in.
func (a *App) SetOwn(ctx context.Context, actor Actor, id string, target, step int, amounts []int, unit string) error {
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if !v.Joined {
			return domain.ErrForbidden
		}
		if unit != v.Unit {
			return domain.ErrUnitChanged
		}
		p, err := tx.Participant(v.ID, actor.UserID)
		if err != nil {
			return err
		}
		if err := v.SetOwn(&p.Own, target, step, amounts, actor.Today); err != nil {
			return err
		}
		return tx.SaveParticipant(v.ID, p)
	})
}

// rulesOf returns the rules of a habit as they apply to one participant.
func rulesOf(tx Tx, habitID string, p domain.Participant) ([]streak.Rule, error) {
	rules, err := tx.Rules(habitID)
	return streak.WithTargets(rules, p.Own.Targets), err
}

// resetOwn returns everyone to the values of the group from today on.
func resetOwn(tx Tx, actor Actor, habitID string) error {
	participants, err := tx.Participants(habitID)
	if err != nil {
		return err
	}
	for _, p := range participants {
		if !p.Own.Any() {
			continue
		}
		p.Own = domain.Own{Targets: streak.ChangeTarget(p.Own.Targets, 0, actor.Today)}
		if err := tx.SaveParticipant(habitID, p); err != nil {
			return err
		}
	}
	return nil
}
