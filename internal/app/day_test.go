package app_test

import (
	"testing"
	"testing/synctest"
	"time"

	"habit-tracker/internal/domain"
)

func (t pushTest) set(now string) {
	t.Helper()
	var err error
	*t.now, err = time.Parse("2006-01-02 15:04", now)
	expect(t.T, err, nil)
}

// The hours after midnight belong to the day before.
func TestRemindersAtNight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPushTest(t)
		lars := register(t, p.App, "lars")
		p.device(lars, "phone", 1, "")
		run := create(t, p.App, lars, "Run").ID
		expect(t, p.SetReminder(t.Context(), lars, run, "00:30"), nil) // at noon, so still to come
		p.want("2026-12-31 00:30", "phone Run")
		p.want("2026-12-31 00:31")

		lars.Today = "2026-12-31"
		log(t, p.App, lars, run, "2026-12-31")
		p.want("2027-01-01 00:30") // done, although nothing is logged for January 1
		p.want("2027-01-02 00:30", "phone Run")

		p.set("2027-01-03 00:10")
		_, err := p.EndDay(t.Context(), lars, "2027-01-02")
		expect(t, err, nil)
		p.want("2027-01-03 00:30")
		p.want("2027-01-04 00:30", "phone Run")

		// One from before 4:00 does not come again when the next day starts.
		expect(t, p.SetReminder(t.Context(), lars, run, "03:30"), nil)
		p.want("2027-01-04 03:30", "phone Run")
		p.want("2027-01-04 04:10")

		// Set at night: that night is still to come, the evening before is over.
		p.set("2027-01-05 01:00")
		expect(t, p.SetReminder(t.Context(), lars, run, "02:00"), nil)
		p.want("2027-01-05 02:00", "phone Run")
		p.set("2027-01-06 01:00")
		expect(t, p.SetReminder(t.Context(), lars, run, "01:00"), nil)
		p.want("2027-01-06 01:00")
	})
}

func TestEndingTheDayReachesAllDevices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPushTest(t)
		lars := register(t, p.App, "lars")
		p.set("2027-01-01 01:00")
		answers := make(chan string, 2)
		wait := func(known string) {
			go func() {
				day, err := p.WaitForDay(t.Context(), lars, known)
				if err != nil {
					t.Error(err)
				}
				answers <- day
			}()
			synctest.Wait()
		}
		want := func(day string) {
			t.Helper()
			synctest.Wait()
			select {
			case got := <-answers:
				if got != day {
					t.Errorf("got %q, want %q", got, day)
				}
			default:
				t.Errorf("no answer, want %q", day)
			}
		}
		const ended = "2026-12-31"
		wait("")
		wait("")
		if len(answers) > 0 {
			t.Error("answered before anything happened")
		}
		_, err := p.EndDay(t.Context(), lars, ended)
		expect(t, err, nil)
		want(ended)
		want(ended)
		wait("") // missed it
		want(ended)

		wait(ended)
		_, err = p.ReopenDay(t.Context(), lars)
		expect(t, err, nil)
		want("")

		wait("")
		time.Sleep(time.Minute) // before a proxy gives up
		want("")

		wait("")
		p.Stop()
		want("")

		_, err = p.EndDay(t.Context(), lars, "2027-01-01")
		expect(t, err, domain.ErrWrongClock)
	})
}
