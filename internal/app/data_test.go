package app_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

func export(t *testing.T, core *app.App, actor app.Actor) app.Data {
	t.Helper()
	data, err := core.Export(t.Context(), actor)
	expect(t, err, nil)
	return data
}

func TestImportRestoresAnExport(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	early := on(member, "2026-12-01")
	water := create(t, core, early, "Water").ID
	log(t, core, member, water, "2026-11-20", "2026-12-20", "2026-12-21", "2026-12-28", "2026-12-29")
	_, err := core.SetNote(t.Context(), member, water, "2026-12-22", "Müde, \"sehr\"\n<b> 😴")
	expect(t, err, nil)
	expect(t, core.AddBreak(t.Context(), member, water, "2026-12-22", "2026-12-24"), nil)
	expect(t, core.AddBreak(t.Context(), member, "", "2026-12-27", "2026-12-27"), nil)
	expect(t, core.AddBreak(t.Context(), member, "", "2027-02-01", ""), nil)
	expect(t, core.ArchiveHabit(t.Context(), on(member, "2026-12-25"), water), nil)
	expect(t, core.RestoreHabit(t.Context(), on(member, "2026-12-27"), water), nil)
	drink := daily(2000)
	drink.Unit, drink.Step, drink.Amounts = "ml", 250, []int{330, 500}
	expect(t, core.UpdateHabit(t.Context(), member, water, drink), nil)
	expect(t, core.SetReminder(t.Context(), member, water, "20:00"), nil)
	expect(t, core.SetPlace(t.Context(), member, water, domain.Place{TimeOfDay: "midday", Category: "Health"}), nil)
	old := create(t, core, early, "Old").ID
	log(t, core, early, old, "2026-12-01")
	for range 2 { // the first time leaves a pause without any day
		expect(t, core.ArchiveHabit(t.Context(), on(member, "2026-12-02"), old), nil)
		expect(t, core.RestoreHabit(t.Context(), on(member, "2026-12-02"), old), nil)
	}
	expect(t, core.ArchiveHabit(t.Context(), on(member, "2026-12-03"), old), nil)
	shared, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, shared.ID, 0, ""), nil)
	log(t, core, member, shared.ID, member.Today)
	log(t, core, owner, shared.ID, owner.Today)

	existing := create(t, core, outsider, "Mine").ID
	expect(t, core.Import(t.Context(), outsider, export(t, core, member)), nil)

	compare := func(got, want []app.Progress) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("habits %v, want %v", names(got), names(want))
		}
		for i := range want {
			g, err := core.Habit(t.Context(), outsider, got[i].ID)
			expect(t, err, nil)
			w, err := core.Habit(t.Context(), member, want[i].ID)
			expect(t, err, nil)
			if w.Group != nil {
				g.Breaks, w.Breaks = nil, nil // group habits hide those from before joining
			}
			if !reflect.DeepEqual(g.Details, w.Details) || g.Group != nil || g.Archived != w.Archived || g.Reminder != w.Reminder || g.Place != w.Place ||
				g.Current != w.Current || g.Longest != w.Longest || g.Total != w.Total || g.Rate != w.Rate ||
				!maps.Equal(g.Days, w.Days) || !maps.Equal(g.Notes, w.Notes) || !slices.Equal(g.Breaks, w.Breaks) {
				t.Errorf("imported %+v\nwant %+v", g, w)
			}
		}
	}
	habits := func(actor app.Actor) []app.Progress {
		t.Helper()
		active, err := core.Habits(t.Context(), actor, false)
		expect(t, err, nil)
		return active
	}
	mine := habits(outsider)
	if mine[0].ID != existing {
		t.Errorf("imported habits must come after the existing one: %v", names(mine))
	}
	compare(mine[1:], habits(member))
	compare(archived(t, core, outsider), archived(t, core, member))

	// A second time adds the habits again, but not the breaks for all habits.
	expect(t, core.Import(t.Context(), outsider, export(t, core, member)), nil)
	if n := len(export(t, core, outsider).Breaks); n != 2 {
		t.Errorf("%d breaks for all habits, want 2", n)
	}

	// An imported habit is as good as any other.
	kept := archived(t, core, outsider)[0].ID
	expect(t, core.RestoreHabit(t.Context(), outsider, kept), nil)
	log(t, core, outsider, kept, outsider.Today)
}

func TestImportRejectsBrokenData(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	pause := func(start, end string) []streak.Pause { return []streak.Pause{{Start: start, End: end}} }
	for name, breakIt := range map[string]func(d *app.HabitData){
		"no name":               func(d *app.HabitData) { d.Name = " " },
		"unknown color":         func(d *app.HabitData) { d.Color = "url(x)" },
		"no rules":              func(d *app.HabitData) { d.Rules = nil },
		"unknown schedule":      func(d *app.HabitData) { d.Rules[0].Kind = "hourly" },
		"bad earlier rule":      func(d *app.HabitData) { d.Rules[0].Target = 0 },
		"rules on the same day": func(d *app.HabitData) { d.Rules[0].From, d.Rules[1].From = "", domain.FirstDay },
		"rule in the future":    func(d *app.HabitData) { d.Rules[1].From = "2027-01-01" },
		"too many rules":        func(d *app.HabitData) { d.Rules = make([]streak.Rule, domain.MaxRules+1) },
		"too many pauses":       func(d *app.HabitData) { d.Pauses = make([]streak.Pause, domain.MaxPauses+1) },
		"pause in the future":   func(d *app.HabitData) { d.Pauses = pause("2027-01-01", "") },
		"pause without a day":   func(d *app.HabitData) { d.Pauses = pause("", "") },
		"pause twice": func(d *app.HabitData) {
			d.Pauses = append(pause("2026-12-01", "2026-12-02"), pause("2026-12-01", "")...)
		},
		"break backwards":      func(d *app.HabitData) { d.Breaks = pause("2026-12-02", "2026-12-01") },
		"joined in the future": func(d *app.HabitData) { d.JoinedOn = "2027-01-01" },
		"future entry":         func(d *app.HabitData) { d.Entries = map[string]int{"2027-01-01": 1} },
		"ancient entry":        func(d *app.HabitData) { d.Entries = map[string]int{"1999-12-31": 1} },
		"no date":              func(d *app.HabitData) { d.Entries = map[string]int{"2026-02-30": 1} },
		"empty entry":          func(d *app.HabitData) { d.Entries = map[string]int{"2026-12-30": 0} },
		"huge entry":           func(d *app.HabitData) { d.Entries = map[string]int{"2026-12-30": domain.MaxCount + 1} },
		"long note":            func(d *app.HabitData) { d.Notes = map[string]string{"2026-12-30": strings.Repeat("ü", 1001)} },
		"no time of day":       func(d *app.HabitData) { d.Reminder = "25:00" },
		"unknown time of day":  func(d *app.HabitData) { d.Place.TimeOfDay = "night" },
		"long category":        func(d *app.HabitData) { d.Place.Category = strings.Repeat("ü", 31) },
		"daily, then quit":     func(d *app.HabitData) { d.Rules[1].Kind = "quit" },
		"reminder to quit": func(d *app.HabitData) {
			d.Rules, d.Reminder = []streak.Rule{{Kind: "quit", Target: 1}}, "20:00"
		},
		"note in the future": func(d *app.HabitData) { d.Notes = map[string]string{"2027-01-01": "x"} },
	} {
		t.Run(name, func(t *testing.T) {
			// The habit before it is fine and must not stay either.
			data := app.Data{Breaks: pause("2026-12-01", ""), Habits: []app.HabitData{habitData(), habitData()}}
			breakIt(&data.Habits[1])
			expect(t, core.Import(t.Context(), actor, data), domain.ErrInvalidFile)
		})
	}
	expect(t, core.Import(t.Context(), actor, app.Data{}), domain.ErrInvalidFile)

	many := app.Data{Habits: slices.Repeat([]app.HabitData{habitData()}, domain.MaxHabits)}
	for i := range many.Habits {
		many.Habits[i] = habitData()
	}
	create(t, core, actor, "One")
	expect(t, core.Import(t.Context(), actor, many), domain.ErrTooManyHabits)
	breaks := app.Data{Habits: []app.HabitData{habitData()}}
	breaks.Habits[0].Breaks = slices.Repeat(pause("2026-12-01", "2026-12-02"), domain.MaxBreaks+1)
	expect(t, core.Import(t.Context(), actor, breaks), domain.ErrTooManyBreaks)

	if data := export(t, core, actor); len(data.Habits) != 1 || len(data.Breaks) != 0 {
		t.Errorf("a failed import left something: %+v", data)
	}
	many.Habits = many.Habits[1:]
	expect(t, core.Import(t.Context(), actor, many), nil)
}

func habitData() app.HabitData {
	d := daily(1)
	return app.HabitData{Habit: domain.Habit{Details: d}, Rules: []streak.Rule{d.Rule, {From: "2026-12-10", Kind: "weekly", Times: 3, Target: 2}}}
}

// Whatever a file says, exactly the archived habits have a running pause.
func TestImportFixesTheArchive(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	active, gone := habitData(), habitData()
	active.Pauses = []streak.Pause{{Start: "2026-12-20"}}
	gone.Archived = true
	expect(t, core.Import(t.Context(), actor, app.Data{Habits: []app.HabitData{active, gone}}), nil)
	data := export(t, core, actor)
	if p := data.Habits[0].Pauses; !slices.Equal(p, []streak.Pause{{Start: "2026-12-20", End: "2026-12-30"}}) {
		t.Errorf("active: %v", p)
	}
	if p := data.Habits[1].Pauses; !slices.Equal(p, []streak.Pause{{Start: "2026-12-30"}}) {
		t.Errorf("archived: %v", p)
	}
}

func TestImportOfAnOlderFile(t *testing.T) {
	core, _ := newApp(t)
	actor := register(t, core, "admin")
	create(t, core, actor, "Run")
	expect(t, core.AddBreak(t.Context(), actor, "", "2026-12-01", ""), nil)
	data := export(t, core, actor)
	expect(t, core.EndBreak(t.Context(), actor, breaksOf(t, core, actor)[0].ID), nil)
	data.Habits[0].Entries = map[string]int{"2026-12-31": 1} // logged where it is already tomorrow
	expect(t, core.Import(t.Context(), actor, data), nil)
	habits, err := core.Habits(t.Context(), actor, false)
	expect(t, err, nil)
	for _, h := range habits {
		if h.Paused || !h.Due {
			t.Errorf("a break that is over came back: %+v", h.Stats)
		}
	}
}
