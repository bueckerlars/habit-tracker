package app

import (
	"context"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// ChallengeProgress is a challenge with what was reached up to today. What others
// contributed to a shared goal is not part of it, only how many did.
type ChallengeProgress struct {
	domain.Challenge
	Sum, Own, Contributors int               // only for a shared goal
	People                 []ChallengePerson // only for the other kind, in the order of the members
}

type ChallengePerson struct {
	User domain.Member
	Days int
}

func (a *App) CreateChallenge(ctx context.Context, actor Actor, groupID int64, c domain.Challenge) error {
	return a.asOwner(ctx, actor, groupID, func(tx Tx, g domain.Group) error {
		if err := checkChallenge(tx, actor, g.ID, &c, ""); err != nil {
			return err
		}
		open, err := tx.OpenChallenges(g.ID, actor.Today)
		if err != nil {
			return err
		}
		if len(open) >= domain.MaxChallenges {
			return domain.ErrTooManyChallenges
		}
		return tx.AddChallenge(c)
	})
}

// UpdateChallenge edits a challenge that has not ended. Once it has started, its kind and habit stay.
func (a *App) UpdateChallenge(ctx context.Context, actor Actor, groupID int64, c domain.Challenge) error {
	return a.asOwner(ctx, actor, groupID, func(tx Tx, g domain.Group) error {
		old, err := tx.Challenge(g.ID, c.ID)
		if err != nil {
			return err
		}
		if old.Until < actor.Today {
			return domain.ErrForbidden
		}
		if old.From <= actor.Today && (c.Kind != old.Kind || c.HabitID != old.HabitID) {
			return domain.ErrInvalid
		}
		if err := checkChallenge(tx, actor, g.ID, &c, old.From); err != nil {
			return err
		}
		return tx.UpdateChallenge(c)
	})
}

func (a *App) DeleteChallenge(ctx context.Context, actor Actor, groupID, id int64) error {
	return a.asOwner(ctx, actor, groupID, func(tx Tx, g domain.Group) error {
		if _, err := tx.Challenge(g.ID, id); err != nil {
			return err
		}
		return tx.DeleteChallenge(id)
	})
}

func checkChallenge(tx Tx, actor Actor, groupID int64, c *domain.Challenge, keptFrom string) error {
	h, err := tx.Habit(c.HabitID)
	if err != nil {
		return err
	}
	if !h.InGroup(groupID) {
		return domain.ErrNotFound
	}
	if h.Archived {
		return domain.ErrForbidden
	}
	return c.Normalize(h.Rule, keptFrom, actor.Today)
}

// loadChallenges returns the running challenges, then the upcoming ones and the latest that have ended.
func loadChallenges(tx Tx, actor Actor, groupID int64, members []domain.Member) ([]ChallengeProgress, error) {
	challenges, err := tx.OpenChallenges(groupID, actor.Today)
	if err != nil {
		return nil, err
	}
	ended, err := tx.EndedChallenges(groupID, actor.Today, domain.ShownChallenges)
	if err != nil {
		return nil, err
	}
	var out []ChallengeProgress
	for _, c := range append(challenges, ended...) {
		p, err := challengeProgress(tx, actor, c, members)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func challengeProgress(tx Tx, actor Actor, c domain.Challenge, members []domain.Member) (ChallengeProgress, error) {
	p := ChallengeProgress{Challenge: c}
	if c.From > actor.Today {
		return p, nil
	}
	list, err := tx.Participants(c.HabitID)
	if err != nil {
		return p, err
	}
	participants := map[int64]domain.Participant{}
	for _, who := range list {
		if who.JoinedOn <= c.Until { // others came after the end
			participants[who.UserID] = who
		}
	}
	reached, err := challengeCounts(tx, actor, c, participants)
	if err != nil {
		return p, err
	}
	if c.Kind == domain.ChallengeTogether {
		p.Own, p.Contributors = reached[actor.UserID], len(reached)
		for _, count := range reached {
			p.Sum += count
		}
		return p, nil
	}
	for _, m := range members {
		if _, ok := participants[m.ID]; ok {
			p.People = append(p.People, ChallengePerson{m, reached[m.ID]})
		}
	}
	return p, nil
}

// challengeCounts returns per participant what counts towards the target, without those who have nothing yet.
func challengeCounts(tx Tx, actor Actor, c domain.Challenge, participants map[int64]domain.Participant) (map[int64]int, error) {
	rules, err := tx.Rules(c.HabitID)
	if err != nil {
		return nil, err
	}
	if rules[0].Quit() {
		return cleanDays(tx, actor, c, rules, participants)
	}
	out := map[int64]int{}
	// One after the other, because each has its own target. Whoever set one for themselves is counted again below.
	// shortcut: a query per rule, half a second for 20 challenges of a habit changed daily for a year; join habit_rules if that happens
	for i, r := range rules {
		from, until := c.From, min(c.Until, actor.Today)
		if i > 0 {
			from = max(from, r.From)
		}
		if i+1 < len(rules) {
			until = min(until, streak.AddDays(rules[i+1].From, -1))
		}
		if from > until {
			continue
		}
		sums, err := tx.EntrySums(c.HabitID, from, until, r.Target)
		if err != nil {
			return nil, err
		}
		for _, s := range sums {
			if c.Kind == domain.ChallengeTogether {
				out[s.UserID] += s.Count
			} else {
				out[s.UserID] += s.Done
			}
		}
	}
	if c.Kind == domain.ChallengeTogether {
		return out, nil
	}
	for id, p := range participants {
		if len(p.Own.Targets) == 0 {
			continue
		}
		entries, err := tx.EntriesBetween(c.HabitID, id, c.From, min(c.Until, actor.Today))
		if err != nil {
			return nil, err
		}
		own := streak.WithTargets(rules, p.Own.Targets)
		out[id] = 0
		for day, count := range entries {
			if count >= streak.RuleOn(own, day).Target {
				out[id]++
			}
		}
	}
	return out, nil
}

// cleanDays counts for a habit to quit. Days without an entry cannot be summed up in the database.
func cleanDays(tx Tx, actor Actor, c domain.Challenge, rules []streak.Rule, participants map[int64]domain.Participant) (map[int64]int, error) {
	h, err := tx.Habit(c.HabitID)
	if err != nil {
		return nil, err
	}
	pauses, err := tx.Pauses(c.HabitID)
	if err != nil {
		return nil, err
	}
	out := map[int64]int{}
	for id, p := range participants {
		breaks, _, err := habitBreaks(tx, actor, h, p, pauses)
		if err != nil {
			return nil, err
		}
		entries, err := tx.EntriesBetween(c.HabitID, id, c.From, c.Until)
		if err != nil {
			return nil, err
		}
		for o := range streak.Outcomes(rules, breaks, entries, p.JoinedOn, c.From, c.Until, actor.Today) {
			if o.Done {
				out[id]++
			}
		}
	}
	return out, nil
}
