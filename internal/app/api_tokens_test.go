package app_test

import (
	"testing"
	"time"

	"habit-tracker/internal/domain"
)

func TestAPITokenUse(t *testing.T) {
	core, now := newApp(t)
	actor := register(t, core, "admin")
	token, err := core.CreateAPIToken(t.Context(), actor, "Test", true, "password1")
	expect(t, err, nil)
	for _, tt := range []struct {
		after time.Duration
		used  time.Time
	}{
		{0, *now},
		{59 * time.Minute, *now}, // only known to the hour, to save writing
		{time.Minute, now.Add(time.Hour)},
	} {
		*now = now.Add(tt.after)
		got, err := core.AuthenticateAPIToken(t.Context(), token, true)
		expect(t, err, nil)
		if got != actor { // UTC without a known time zone
			t.Errorf("actor %+v", got)
		}
		tokens, err := core.APITokens(t.Context(), actor)
		expect(t, err, nil)
		if tokens[0].LastUsed != tt.used.Unix() {
			t.Errorf("last used %d, want %d", tokens[0].LastUsed, tt.used.Unix())
		}
	}
}

// What the app protects is protected here too.
func TestAddToDayFollowsTheRulesOfTheApp(t *testing.T) {
	core, owner, member, stranger, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), on(owner, "2026-12-10"), group, daily(1))
	expect(t, err, nil)

	_, err = core.AddToDay(t.Context(), member, h.ID, "", nil)
	expect(t, err, domain.ErrForbidden) // has not joined
	_, err = core.ActiveHabit(t.Context(), member, h.ID)
	expect(t, err, domain.ErrNotFound)
	_, err = core.AddToDay(t.Context(), stranger, h.ID, "", nil)
	expect(t, err, domain.ErrNotFound)
	tooMuch := domain.MaxCount + 1
	_, err = core.AddToDay(t.Context(), stranger, h.ID, "", &tooMuch)
	expect(t, err, domain.ErrNotFound) // not that the amount is wrong, which would show that the habit exists

	expect(t, core.JoinHabit(t.Context(), member, h.ID, 0, ""), nil)
	_, err = core.AddToDay(t.Context(), member, h.ID, "2026-12-29", nil)
	expect(t, err, domain.ErrBeforeJoining)
	_, err = core.AddToDay(t.Context(), member, h.ID, "", nil)
	expect(t, err, nil)

	entry := domain.EntryID{HabitID: h.ID, UserID: member.UserID, Day: member.Today}
	expect(t, core.Comment(t.Context(), owner, entry, "Nice", 0), nil)
	minus := -1
	_, err = core.AddToDay(t.Context(), member, h.ID, "", &minus)
	expect(t, err, domain.ErrEntryInUse)

	// A change made offline before this one must not replace it.
	p, err := core.SetDayLate(t.Context(), member, h.ID, member.Today, 5, false, 60)
	expect(t, err, nil)
	if p.Days[member.Today].Count != 1 {
		t.Errorf("count %d, want 1", p.Days[member.Today].Count)
	}

	smoking, err := core.CreateHabit(t.Context(), on(member, "2026-12-20"), quitting())
	expect(t, err, nil)
	p, err = core.AddToDay(t.Context(), member, smoking.ID, "", nil)
	expect(t, err, nil)
	if p.Current != 0 || p.Days[member.Today].Count != 1 {
		t.Errorf("streak %d, count %d: want a relapse", p.Current, p.Days[member.Today].Count)
	}
}
