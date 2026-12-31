package app

import (
	"cmp"
	"context"
	"slices"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// Data is what one person can take along: everything of their own except photos.
type Data struct {
	Breaks []streak.Pause // for all habits
	Habits []HabitData
}

// HabitData is a habit with everything its participant stored.
type HabitData struct {
	domain.Habit
	JoinedOn string
	Rules    []streak.Rule  // oldest first
	Pauses   []streak.Pause // while it was archived, oldest first
	Breaks   []streak.Pause // only those for this one habit
	Entries  map[string]int
	Notes    map[string]string
	Reminder string // time of day, empty without one
	Place    domain.Place
}

// OwnPhoto is a photo of the actor with the name of its habit.
type OwnPhoto struct {
	domain.Photo
	HabitName string
}

func habitsWithArchive(tx Tx, userID int64) ([]domain.Habit, error) {
	active, err := tx.HabitsOf(userID, false)
	if err != nil {
		return nil, err
	}
	archived, err := tx.HabitsOf(userID, true)
	return append(active, archived...), err
}

// Transfer runs work that holds someone's whole history in memory. Only one runs at a time.
func (a *App) Transfer(ctx context.Context, work func() error) (err error) {
	if busy := a.transfers.do(ctx, func() { err = work() }); busy != nil {
		return busy
	}
	return
}

// Export returns the actor's own data, without anything that others wrote.
func (a *App) Export(ctx context.Context, actor Actor) (Data, error) {
	return view(ctx, a, func(tx Tx) (data Data, err error) {
		breaks, err := tx.Breaks(actor.UserID)
		if err != nil {
			return
		}
		breaksOf := func(habitID string) (out []streak.Pause) {
			for _, b := range breaks {
				if b.HabitID == habitID {
					out = append(out, b.Pause)
				}
			}
			return
		}
		data.Breaks = breaksOf("")
		habits, err := habitsWithArchive(tx, actor.UserID)
		if err != nil {
			return
		}
		for _, h := range habits {
			d := HabitData{Habit: h, Breaks: breaksOf(h.ID)}
			p, err := tx.Participant(h.ID, actor.UserID)
			if err != nil {
				return data, err
			}
			d.JoinedOn, d.Place, d.Details = p.JoinedOn, p.Place, h.With(p.Own)
			if d.Rules, err = rulesOf(tx, h.ID, p); err != nil {
				return data, err
			}
			if d.Pauses, err = tx.Pauses(h.ID); err != nil {
				return data, err
			}
			if d.Entries, err = tx.Entries(h.ID, actor.UserID); err != nil {
				return data, err
			}
			if d.Notes, err = tx.Notes(h.ID, actor.UserID); err != nil {
				return data, err
			}
			if d.Reminder, err = tx.Reminder(h.ID, actor.UserID); err != nil {
				return data, err
			}
			data.Habits = append(data.Habits, d)
		}
		return
	})
}

// OwnPhotos lists the actor's photos by day. Photo loads each image, so that no
// transaction stays open during a long download.
func (a *App) OwnPhotos(ctx context.Context, actor Actor) ([]OwnPhoto, error) {
	return view(ctx, a, func(tx Tx) ([]OwnPhoto, error) {
		habits, err := habitsWithArchive(tx, actor.UserID)
		if err != nil {
			return nil, err
		}
		names := make(map[string]string, len(habits))
		for _, h := range habits {
			names[h.ID] = h.Name
		}
		photos, err := tx.PhotosOf(actor.UserID)
		out := make([]OwnPhoto, len(photos))
		for i, p := range photos {
			out[i] = OwnPhoto{p, names[p.Entry.HabitID]}
		}
		return out, err
	})
}

// Import adds habits as new personal ones after the existing ones: all of them or
// none. Breaks for all habits are added unless one with the same start exists: it may
// have been ended since the export.
func (a *App) Import(ctx context.Context, actor Actor, data Data) error {
	// The file can come from a place where it is already tomorrow.
	latest := a.now().UTC().Add(14 * time.Hour).Format(streak.DayFormat)
	// Checked before the transaction, which keeps others from writing.
	if len(data.Habits) == 0 {
		return domain.ErrInvalidFile
	}
	for i := range data.Habits {
		if data.Habits[i].normalize(actor.Today, latest) != nil {
			return domain.ErrInvalidFile
		}
	}
	return a.run(ctx, func(tx Tx) error {
		count, err := tx.CountHabits(actor.UserID)
		if err != nil {
			return err
		}
		if count+len(data.Habits) > domain.MaxHabits {
			return domain.ErrTooManyHabits
		}
		breaks, err := tx.Breaks(actor.UserID)
		if err != nil {
			return err
		}
		addBreak := func(habitID string, p streak.Pause) error {
			if habitID == "" && slices.ContainsFunc(breaks, func(b domain.Break) bool { return b.HabitID == "" && b.Start == p.Start }) {
				return nil
			}
			until := ""
			if p.End != "" {
				until = streak.AddDays(p.End, -1)
			}
			b, err := domain.NewBreak(habitID, p.Start, until, actor.Today)
			if err != nil {
				return domain.ErrInvalidFile
			}
			if len(breaks) >= domain.MaxBreaks {
				return domain.ErrTooManyBreaks
			}
			breaks = append(breaks, b)
			return tx.AddBreak(actor.UserID, b)
		}
		for _, p := range data.Breaks {
			if err := addBreak("", p); err != nil {
				return err
			}
		}
		position, err := tx.LastPosition(actor.UserID)
		if err != nil {
			return err
		}
		for _, d := range data.Habits {
			position++
			id, err := importHabit(tx, domain.Participant{UserID: actor.UserID, JoinedOn: d.JoinedOn, Position: position, Place: d.Place}, d)
			if err != nil {
				return err
			}
			if err := a.saveReminder(tx, domain.Reminder{HabitID: id, UserID: actor.UserID}, d.Reminder); err != nil {
				return err
			}
			for _, p := range d.Breaks {
				if err := addBreak(id, p); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func importHabit(tx Tx, p domain.Participant, d HabitData) (id string, err error) {
	if id, err = tx.AddHabit(d.Habit); err != nil {
		return
	}
	if err = tx.SetRules(id, d.Rules); err != nil {
		return
	}
	for _, pause := range d.Pauses {
		if err = tx.SavePause(id, pause); err != nil {
			return
		}
	}
	if err = tx.SaveParticipant(id, p); err != nil {
		return
	}
	if err = tx.AddEntries(id, p.UserID, d.Entries); err != nil {
		return
	}
	return id, tx.AddNotes(id, p.UserID, d.Notes)
}

// normalize validates a habit from outside and turns it into a personal one.
// Breaks are checked when they are added.
func (d *HabitData) normalize(today, latest string) error {
	d.Group = nil
	logged := func(day string) bool { return streak.ValidDay(day) && day >= domain.FirstDay && day <= latest }

	if len(d.Rules) == 0 || len(d.Rules) > domain.MaxRules || len(d.Pauses) > domain.MaxPauses {
		return domain.ErrInvalid
	}
	d.Rules[0].From = domain.FirstDay // the first schedule covers all days before the next one
	for i, r := range d.Rules {
		if !logged(r.From) || i > 0 && (r.From <= d.Rules[i-1].From || r.Quit() != d.Rules[0].Quit()) {
			return domain.ErrInvalid
		}
		d.Rule = r // the last one stays, it is the current one
		if err := d.Normalize(); err != nil {
			return err
		}
		d.Rules[i] = d.Rule
	}

	if err := domain.CheckReminder(d.Reminder); err != nil {
		return err
	}
	if err := d.Place.Normalize(); err != nil {
		return err
	}
	if d.Rule.Quit() && d.Reminder != "" {
		return domain.ErrInvalid
	}
	d.JoinedOn = cmp.Or(d.JoinedOn, today)
	if !logged(d.JoinedOn) {
		return domain.ErrInvalid
	}

	// As after archiving or restoring: exactly the archived habits have a running pause.
	var pauses []streak.Pause
	running := false
	for i, p := range d.Pauses {
		if p.End == "" && !d.Archived {
			p.End = today
		}
		if !logged(p.Start) || p.End != "" && !logged(p.End) || i > 0 && p.Start <= d.Pauses[i-1].Start {
			return domain.ErrInvalid
		}
		running = running || p.End == ""
		if p.End == "" || p.Start < p.End { // restoring on the same day leaves one without any day
			pauses = append(pauses, p)
		}
	}
	if d.Archived && !running {
		pauses = append(pauses, streak.Pause{Start: today})
	}
	d.Pauses = pauses

	for day, count := range d.Entries {
		if !logged(day) || count < 1 || count > domain.MaxCount {
			return domain.ErrInvalid
		}
	}
	for day, text := range d.Notes {
		text, err := domain.NormalizeNote(text)
		if err != nil || text == "" || !logged(day) {
			return domain.ErrInvalid
		}
		d.Notes[day] = text
	}
	return nil
}
