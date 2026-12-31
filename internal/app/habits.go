package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// HabitView is a habit as the actor sees it. The habit has the values for everyone; Personal applies the own ones.
type HabitView struct {
	domain.Habit
	CanEdit  bool
	Joined   bool         // the actor participates
	Reminder string       // time of day for the actor, empty without one
	Place    domain.Place // in the list of the actor
	Own      domain.Own   // of the actor or, in Progress, of the participant; the amounts are only for themselves
	SomeOwn  bool         // someone has own values; only set for who can edit a group habit
}

// Personal returns the details with the own values in Own.
func (v HabitView) Personal() domain.Details { return v.With(v.Own) }

// Progress is one participant's view of a habit.
type Progress struct {
	HabitView
	streak.Stats
	Breaks   []streak.Pause    // of the participant, up to today
	FirstDay string            // first day that can be logged; empty for personal habits
	Shares   []int64           // groups, only for the actor's own habits
	Photo    domain.Photo      // of today's entry
	Notes    map[string]string // private texts per day, only for the actor's own full history
	Weekdays []streak.Share    // of the rolling year, like Notes; see streak.HabitByWeekday
}

// viewHabit returns a habit the actor may see as participant or group member,
// otherwise ErrNotFound. Habits that others merely shared are not included.
func viewHabit(tx Tx, actor Actor, id string) (HabitView, error) {
	h, err := tx.Habit(id)
	if err != nil {
		return HabitView{}, err
	}
	return newHabitView(tx, actor, h)
}

func newHabitView(tx Tx, actor Actor, h domain.Habit) (HabitView, error) {
	v := HabitView{Habit: h, CanEdit: h.Group == nil || h.Group.OwnerID == actor.UserID}
	if h.Group != nil && v.CanEdit {
		participants, err := tx.Participants(h.ID)
		if err != nil {
			return HabitView{}, err
		}
		v.SomeOwn = slices.ContainsFunc(participants, func(p domain.Participant) bool { return p.Own.Any() })
	}
	p, err := tx.Participant(h.ID, actor.UserID)
	if err == nil {
		v.Joined, v.Place, v.Own = true, p.Place, p.Own
		v.Reminder, err = tx.Reminder(h.ID, actor.UserID)
		return v, err
	}
	if !errors.Is(err, domain.ErrNotFound) || h.Group == nil {
		return HabitView{}, err
	}
	return v, requireMember(tx, h.Group.ID, actor.UserID)
}

func editableHabit(tx Tx, actor Actor, id string) (domain.Habit, error) {
	v, err := viewHabit(tx, actor, id)
	if err == nil && !v.CanEdit {
		err = domain.ErrForbidden
	}
	return v.Habit, err
}

// loadProgress adds a participant's entries and statistics to a habit. The caller
// checks access. Unless full is set, only the days of the rolling year are included.
func loadProgress(tx Tx, actor Actor, v HabitView, userID int64, full bool) (p Progress, err error) {
	p.HabitView = v
	participant, err := tx.Participant(v.ID, userID)
	if err != nil {
		return
	}
	if v.Group != nil {
		p.FirstDay = participant.JoinedOn
	}
	p.Own = participant.Own
	if userID != actor.UserID {
		p.Own.Step, p.Own.Amounts = 0, nil
	}
	rules, err := rulesOf(tx, v.ID, participant)
	if err != nil {
		return
	}
	pauses, err := tx.Pauses(v.ID)
	if err != nil {
		return
	}
	breaks, visible, err := habitBreaks(tx, actor, v.Habit, participant, pauses)
	if err != nil {
		return
	}
	p.Breaks = visible
	entries, err := tx.Entries(v.ID, userID)
	if err != nil {
		return
	}
	p.Stats = streak.Compute(rules, append(pauses, breaks...), entries, participant.JoinedOn, actor.Today)
	p.Paused = p.Paused && !v.Archived // being archived is not a break
	if !full {
		p.dropOldDays(actor.Today)
	} else if userID == actor.UserID {
		p.Weekdays = streak.HabitByWeekday(v.Rule, streak.Outcomes(rules, append(pauses, breaks...), entries, participant.JoinedOn,
			streak.YearStart(actor.Today), actor.Today, actor.Today))
	}
	if p.Photo, err = tx.Photo(domain.EntryID{HabitID: v.ID, UserID: userID, Day: actor.Today}); err != nil {
		return
	}
	if userID == actor.UserID {
		p.Shares, err = tx.Shares(v.ID)
	}
	return
}

// dropOldDays keeps only the days and breaks that the rolling year grid can show.
func (p *Progress) dropOldDays(today string) {
	since := streak.AddDays(today, -371)
	maps.DeleteFunc(p.Days, func(d string, _ streak.Day) bool { return d < since })
	p.Breaks = slices.DeleteFunc(p.Breaks, func(b streak.Pause) bool { return b.End <= since })
}

func ownProgress(tx Tx, actor Actor, id string, full bool) (Progress, error) {
	v, err := viewHabit(tx, actor, id)
	if err != nil {
		return Progress{}, err
	}
	p, err := loadProgress(tx, actor, v, actor.UserID, full)
	if err == nil && full {
		p.Notes, err = tx.Notes(v.ID, actor.UserID) // not in loadProgress, which also serves other people
	}
	return p, err
}

// Habit returns the actor's own progress with its full history.
func (a *App) Habit(ctx context.Context, actor Actor, id string) (Progress, error) {
	return view(ctx, a, func(tx Tx) (Progress, error) { return ownProgress(tx, actor, id, true) })
}

// Habits returns the actor's active or archived habits in their own order.
func (a *App) Habits(ctx context.Context, actor Actor, archived bool) ([]Progress, error) {
	return view(ctx, a, func(tx Tx) ([]Progress, error) {
		habits, err := tx.HabitsOf(actor.UserID, archived)
		if err != nil {
			return nil, err
		}
		out := make([]Progress, 0, len(habits))
		for _, h := range habits {
			v, err := newHabitView(tx, actor, h)
			if err != nil {
				return nil, err
			}
			p, err := loadProgress(tx, actor, v, actor.UserID, false)
			if err != nil {
				return nil, err
			}
			out = append(out, p)
		}
		return out, nil
	})
}

func (a *App) CreateHabit(ctx context.Context, actor Actor, d domain.Details) (Progress, error) {
	return query(ctx, a, func(tx Tx) (Progress, error) { return createHabit(tx, actor, nil, d) })
}

// createHabit adds a habit that the actor participates in; without a group it is personal.
func createHabit(tx Tx, actor Actor, group *domain.HabitGroup, d domain.Details) (p Progress, err error) {
	if err = d.Normalize(); err != nil {
		return
	}
	count, err := tx.CountHabits(actor.UserID)
	if err != nil {
		return
	}
	if count >= domain.MaxHabits {
		return p, domain.ErrTooManyHabits
	}
	id, err := tx.AddHabit(domain.Habit{Details: d, Group: group})
	if err != nil {
		return
	}
	d.Rule.From = domain.FirstDay // the first schedule also covers days before the habit existed
	if err = tx.SetRules(id, []streak.Rule{d.Rule}); err != nil {
		return
	}
	if err = addParticipant(tx, actor, id); err != nil {
		return
	}
	return ownProgress(tx, actor, id, false)
}

func (a *App) UpdateHabit(ctx context.Context, actor Actor, id string, d domain.Details) error {
	return a.run(ctx, func(tx Tx) error {
		h, err := editableHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if d.Step == 0 { // from a browser that still runs a version before 0.7
			d.Unit, d.Step = h.Unit, h.Step
		}
		if d.Amounts == nil { // from a browser that does not know them yet
			d.Amounts = h.Amounts
		}
		if err := d.Normalize(); err != nil {
			return err
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		if h.Rule.Quit() != d.Rule.Quit() {
			return domain.ErrInvalid // the entries would change their meaning
		}
		if d.Unit != h.Unit { // own values would mean something else
			if err := resetOwn(tx, actor, h.ID); err != nil {
				return err
			}
		}
		h.Details = d
		if err := tx.UpdateHabit(h); err != nil {
			return err
		}
		rules, err := tx.Rules(h.ID)
		if err != nil {
			return err
		}
		return tx.SetRules(h.ID, streak.Change(rules, d.Rule, actor.Today))
	})
}

// DeleteHabit permanently deletes an archived habit.
func (a *App) DeleteHabit(ctx context.Context, actor Actor, id string) error {
	return a.run(ctx, func(tx Tx) error {
		h, err := editableHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if !h.Archived {
			return domain.ErrArchiveFirst
		}
		if h.Group != nil {
			return deleteGroupHabit(tx, actor, h)
		}
		return tx.DeleteHabit(h.ID)
	})
}

func (a *App) ArchiveHabit(ctx context.Context, actor Actor, id string) error {
	return a.run(ctx, func(tx Tx) error {
		h, err := editableHabit(tx, actor, id)
		if err != nil || h.Archived {
			return err
		}
		return archive(tx, actor, h)
	})
}

func archive(tx Tx, actor Actor, h domain.Habit) error {
	h.Archived = true
	if err := tx.UpdateHabit(h); err != nil {
		return err
	}
	return tx.SavePause(h.ID, streak.Pause{Start: actor.Today})
}

func (a *App) RestoreHabit(ctx context.Context, actor Actor, id string) error {
	return a.run(ctx, func(tx Tx) error {
		h, err := editableHabit(tx, actor, id)
		if err != nil {
			return err
		}
		h.Archived = false
		if err := tx.UpdateHabit(h); err != nil {
			return err
		}
		pauses, err := tx.Pauses(h.ID)
		if err != nil {
			return err
		}
		for _, p := range pauses {
			if p.End == "" {
				p.End = actor.Today
				if err := tx.SavePause(h.ID, p); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// SetDay logs a count for a day; 0 removes the entry. If something is attached to
// the entry, that needs discard.
func (a *App) SetDay(ctx context.Context, actor Actor, id string, day string, count int, discard bool) (Progress, error) {
	return a.SetDayLate(ctx, actor, id, day, count, discard, 0)
}

// SetDayLate is SetDay for a change that was made some seconds ago, without a
// connection. It does nothing if the entry was changed since then.
func (a *App) SetDayLate(ctx context.Context, actor Actor, id string, day string, count int, discard bool, secondsAgo float64) (Progress, error) {
	return query(ctx, a, func(tx Tx) (Progress, error) { return a.setDay(tx, actor, id, day, count, discard, secondsAgo) })
}

func (a *App) setDay(tx Tx, actor Actor, id string, day string, count int, discard bool, secondsAgo float64) (p Progress, err error) {
	if secondsAgo < 0 {
		return p, domain.ErrInvalid
	}
	if secondsAgo > domain.MaxChangeAge.Seconds() {
		return p, domain.ErrChangeTooOld
	}
	v, err := viewHabit(tx, actor, id)
	if err != nil {
		return
	}
	participant, err := tx.Participant(v.ID, actor.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return p, domain.ErrForbidden // a group member who has not joined the habit
	} else if err != nil {
		return
	}
	if err = v.CheckEntry(participant, day, actor.Today, count); err != nil {
		return
	}
	entry, now := domain.EntryID{HabitID: v.ID, UserID: actor.UserID, Day: day}, a.now()
	madeAt := now.Add(-time.Duration(secondsAgo * float64(time.Second)))
	changed, err := tx.EntryChanged(entry)
	if err != nil {
		return
	}
	if secondsAgo > 0 && changed.After(madeAt) {
		return ownProgress(tx, actor, v.ID, true)
	}
	if count == 0 && !discard {
		if err = requireUnused(tx, entry); err != nil {
			return
		}
	}
	if err = tx.SetEntry(v.ID, actor.UserID, day, count); err != nil {
		return
	}
	if err = tx.SaveEntryChange(entry, madeAt); err != nil {
		return
	}
	if err = tx.DeleteEntryChanges(now.Add(-domain.MaxChangeAge)); err != nil {
		return
	}
	return ownProgress(tx, actor, v.ID, true)
}

// SetNote saves the actor's private note for a day, with or without an entry. An
// empty text deletes it, which is allowed even on archived habits.
func (a *App) SetNote(ctx context.Context, actor Actor, id string, day, text string) (Progress, error) {
	return query(ctx, a, func(tx Tx) (p Progress, err error) {
		if text, err = domain.NormalizeNote(text); err != nil {
			return
		}
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return
		}
		if !v.Joined {
			return p, domain.ErrForbidden
		}
		if text != "" {
			participant, err := tx.Participant(v.ID, actor.UserID)
			if err != nil {
				return p, err
			}
			if err := v.CheckEntry(participant, day, actor.Today, 0); err != nil {
				return p, err
			}
		}
		if err = tx.SetNote(v.ID, actor.UserID, day, text); err != nil {
			return
		}
		return ownProgress(tx, actor, v.ID, true)
	})
}

// ReorderHabits sets the order of the actor's own list and ignores habits they do not track.
func (a *App) ReorderHabits(ctx context.Context, actor Actor, ids []string) error {
	return a.run(ctx, func(tx Tx) error {
		for i, id := range ids {
			p, err := tx.Participant(id, actor.UserID)
			if errors.Is(err, domain.ErrNotFound) {
				continue
			} else if err != nil {
				return err
			}
			p.Position = i
			if err := tx.SaveParticipant(id, p); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetPlace sorts a habit into the actor's own list.
func (a *App) SetPlace(ctx context.Context, actor Actor, id string, place domain.Place) error {
	if err := place.Normalize(); err != nil {
		return err
	}
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if !v.Joined || v.Archived {
			return domain.ErrForbidden
		}
		p, err := tx.Participant(v.ID, actor.UserID)
		if err != nil {
			return err
		}
		p.Place = place
		return tx.SaveParticipant(v.ID, p)
	})
}

// ShareHabit replaces the set of groups that can see a personal habit.
func (a *App) ShareHabit(ctx context.Context, actor Actor, id string, groupIDs []int64) error {
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if v.Group != nil {
			return domain.ErrForbidden
		}
		for _, g := range groupIDs {
			if err := requireMember(tx, g, actor.UserID); err != nil {
				return err
			}
		}
		return tx.SetShares(v.ID, groupIDs)
	})
}
