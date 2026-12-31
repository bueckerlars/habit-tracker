package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// SetReminder sets when the actor is reminded of a habit, on their own clock. An empty time switches it off.
func (a *App) SetReminder(ctx context.Context, actor Actor, id string, at string) error {
	if err := domain.CheckReminder(at); err != nil {
		return err
	}
	return a.run(ctx, func(tx Tx) error {
		v, err := viewHabit(tx, actor, id)
		if err != nil {
			return err
		}
		if !v.Joined || v.Archived || v.Rule.Quit() {
			return domain.ErrForbidden
		}
		return a.saveReminder(tx, domain.Reminder{HabitID: v.ID, UserID: actor.UserID}, at)
	})
}

// timeOfDay makes clock times sort within a day, whose last hours come after midnight.
func timeOfDay(clock string) string {
	if clock < fmt.Sprintf("%02d:00", streak.DayEnds) {
		return "late " + clock
	}
	return clock
}

// saveReminder starts tomorrow if the time has passed today.
func (a *App) saveReminder(tx Tx, r domain.Reminder, at string) error {
	if at == "" {
		return tx.RemoveReminder(r.HabitID, r.UserID)
	}
	u, err := tx.User(r.UserID)
	if err != nil {
		return err
	}
	handledOn := ""
	if now := inZone(a.now(), u.TimeZone); timeOfDay(at) <= timeOfDay(now.Format(domain.ClockFormat)) {
		handledOn = streak.Today(now)
	}
	return tx.SaveReminder(r, at, handledOn)
}

// WatchReminders sends reminders at the start of every minute until ctx ends.
func (a *App) WatchReminders(ctx context.Context) {
	for {
		if err := a.SendReminders(ctx); err != nil && ctx.Err() == nil {
			slog.Error("reminders failed, trying again in a minute", "error", err)
		}
		now := time.Now()
		select {
		case <-ctx.Done():
			return
		case <-time.After(now.Truncate(time.Minute).Add(time.Minute).Sub(now)):
		}
	}
}

// SendReminders sends what has come due within the last hour and was not handled that day.
func (a *App) SendReminders(ctx context.Context) error {
	type reminder struct {
		domain.Reminder
		day string
	}
	var handled []reminder
	open := map[int64][]string{} // names of habits per user
	err := a.store.InReadTx(ctx, func(tx Tx) error {
		zones, err := tx.ReminderZones()
		if err != nil {
			return err
		}
		for _, zone := range zones {
			now := inZone(a.now(), zone)
			today, until := streak.Today(now), now.Format(domain.ClockFormat)
			// By the clock and not by elapsed time, so that a skipped hour in spring loses no reminder.
			from := fmt.Sprintf("%02d:%02d", max(0, now.Hour()-1), now.Minute())
			if h := now.Hour(); h == 0 || h == streak.DayEnds {
				from = fmt.Sprintf("%02d:00", h) // those before midnight are late, those before 4:00 belong to yesterday
			}
			due, err := tx.DueReminders(zone, from, until, today, now)
			if err != nil {
				return err
			}
			for _, r := range due {
				p, err := ownProgress(tx, Actor{UserID: r.UserID, Today: today}, r.HabitID, false)
				if err != nil && !errors.Is(err, domain.ErrNotFound) { // one without its habit must not hold up all others
					return err
				}
				u, err := tx.User(r.UserID)
				if err != nil {
					return err
				}
				if p.Due && !p.DoneToday && u.Today(now) == today { // not after they ended the day
					open[r.UserID] = append(open[r.UserID], p.Name)
				}
				handled = append(handled, reminder{r, today})
			}
		}
		return nil
	})
	if err != nil || len(handled) == 0 {
		return err
	}
	// Noted before sending: one that is lost in a crash is better than one that comes again and again.
	err = a.run(ctx, func(tx Tx) (err error) {
		for _, r := range handled {
			err = errors.Join(err, tx.MarkReminder(r.Reminder, r.day))
		}
		return
	})
	if err != nil {
		return err
	}
	for userID, names := range open {
		a.notify(userID, Message{Kind: "reminder", Names: names, Path: "/"})
	}
	return nil
}
