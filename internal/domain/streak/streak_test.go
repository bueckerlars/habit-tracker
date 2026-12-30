package streak

import (
	"testing"
	"time"
)

// 2026-12-28 is a Monday.
func TestStreaks(t *testing.T) {
	daily := Rule{Kind: "daily", Target: 1}
	weekly := func(from string, n int) Rule { return Rule{From: from, Kind: "weekly", Times: n, Target: 1} }
	done := func(days ...string) map[string]int {
		m := map[string]int{}
		for _, d := range days {
			m["2026-12-"+d] = 1
		}
		return m
	}
	tests := []struct {
		name             string
		rules            []Rule
		pauses           []Pause
		entries          map[string]int
		today            string
		current, longest int
	}{
		{"nothing logged", []Rule{daily}, nil, nil, "2026-12-30", 0, 0},
		{"open today keeps the streak", []Rule{daily}, nil, done("28", "29"), "2026-12-30", 2, 2},
		{"missed yesterday breaks it", []Rule{daily}, nil, done("26", "27", "28"), "2026-12-30", 0, 3},
		{
			"below target does not count",
			[]Rule{{Kind: "daily", Target: 3}},
			nil,
			map[string]int{"2026-12-28": 3, "2026-12-29": 2},
			"2026-12-30", 0, 1,
		},
		{
			"free weekdays are neutral",
			[]Rule{{Kind: "weekdays", Weekdays: 0b10101, Target: 1}},
			nil,
			done("21", "22", "23", "25", "28"), "2026-12-29", 4, 4,
		},
		{
			"weekly counts weeks",
			[]Rule{weekly("", 2)},
			nil,
			done("14", "15", "21", "27", "28"), "2026-12-30", 2, 2,
		},
		{
			"weekly current week counts once met",
			[]Rule{weekly("", 2)},
			nil,
			done("21", "27", "28", "29"), "2026-12-30", 2, 2,
		},
		{
			"weekly missed week breaks it",
			[]Rule{weekly("", 2)},
			nil,
			done("07", "08", "14", "15", "21"), "2026-12-30", 0, 2,
		},
		{
			"pause does not break it",
			[]Rule{daily},
			[]Pause{{"2026-12-22", "2026-12-28"}},
			done("20", "21", "22", "28", "29"), "2026-12-30", 5, 5,
		},
		{
			"weekly pause does not break it",
			[]Rule{weekly("", 2)},
			[]Pause{{"2026-12-16", "2026-12-26"}},
			done("07", "08", "28", "29"), "2026-12-30", 2, 2,
		},
		{
			"overlapping pauses add up, and logged days in them count",
			[]Rule{daily},
			[]Pause{{"2026-12-24", ""}, {"2026-12-22", "2026-12-26"}},
			done("20", "21", "25"), "2026-12-30", 3, 3,
		},
		{
			"a pause before the first entry does nothing",
			[]Rule{daily},
			[]Pause{{"2026-11-01", "2026-12-28"}},
			done("28", "29"), "2026-12-30", 2, 2,
		},
		{
			"an ended pause is due again at once",
			[]Rule{daily},
			[]Pause{{"2026-12-22", "2026-12-29"}},
			done("20", "21"), "2026-12-30", 0, 2,
		},
		{
			"weekly pause from the middle of a week until now",
			[]Rule{weekly("", 2)},
			[]Pause{{"2026-12-23", ""}},
			done("14", "15", "21"), "2026-12-30", 1, 1,
		},
		{
			"weekly goal met in a week with a pause",
			[]Rule{weekly("", 2)},
			[]Pause{{"2026-12-23", "2026-12-26"}},
			done("14", "15", "21", "27"), "2026-12-30", 2, 2,
		},
		{
			"raised target keeps old days",
			[]Rule{daily, {From: "2026-12-29", Kind: "daily", Target: 5}},
			nil,
			map[string]int{"2026-12-27": 1, "2026-12-28": 1, "2026-12-29": 5},
			"2026-12-30", 3, 3,
		},
		{
			"raised weekly goal keeps old weeks",
			[]Rule{weekly("", 2), weekly("2026-12-24", 5)},
			nil,
			done("14", "15", "21", "22"), "2026-12-30", 1, 1,
		},
		{
			"daily to weekly converts to weeks",
			[]Rule{daily, weekly("2026-12-28", 2)},
			nil,
			done("19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29"), "2026-12-30", 3, 3,
		},
		{
			"weekly to daily converts to days",
			[]Rule{weekly("", 2), {From: "2026-12-28", Kind: "daily", Target: 1}},
			nil,
			done("21", "22", "28", "29"), "2026-12-30", 4, 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Compute(tt.rules, tt.pauses, tt.entries, "2026-12-14", tt.today)
			if s.Current != tt.current || s.Longest != tt.longest {
				t.Errorf("current %d longest %d, want %d and %d", s.Current, s.Longest, tt.current, tt.longest)
			}
		})
	}
}

func TestDueLevelsAndRate(t *testing.T) {
	weekly := []Rule{{Kind: "weekly", Times: 2, Target: 1}}
	met := map[string]int{"2026-12-28": 1, "2026-12-29": 1}
	if Compute(weekly, nil, met, "2026-12-28", "2026-12-30").Due {
		t.Error("weekly goal met before today should not be due")
	}
	if !Compute(weekly, nil, met, "2026-12-28", "2026-12-29").Due {
		t.Error("a habit that met its goal today should stay in the due list")
	}
	s := Compute([]Rule{{Kind: "daily", Target: 8}}, nil,
		map[string]int{"2026-12-26": 1, "2026-12-27": 4, "2026-12-28": 7, "2026-12-29": 9}, "2026-12-26", "2026-12-30")
	for d, want := range map[string]int{"2026-12-26": 1, "2026-12-27": 2, "2026-12-28": 3, "2026-12-29": 4} {
		if s.Days[d].Level != want {
			t.Errorf("%s: level %d, want %d", d, s.Days[d].Level, want)
		}
	}
	if s.Rate != 25 {
		t.Errorf("rate %d, want 25 (today is still open)", s.Rate)
	}
}

func TestPausedToday(t *testing.T) {
	daily := []Rule{{Kind: "daily", Target: 1}}
	weekly := []Rule{{Kind: "weekly", Times: 4, Target: 1}}
	tests := []struct {
		name        string
		rules       []Rule
		pause       Pause
		entries     []string
		paused, due bool
		rate        int
	}{
		{"running", daily, Pause{"2026-12-29", ""}, []string{"2026-12-28"}, true, false, 100},
		{"last day", daily, Pause{"2026-12-29", "2026-12-31"}, []string{"2026-12-28"}, true, false, 100},
		{"over since today", daily, Pause{"2026-12-29", "2026-12-30"}, []string{"2026-12-28"}, false, true, 100},
		{"planned", daily, Pause{"2026-12-31", ""}, []string{"2026-12-28"}, false, true, 50},
		{"logged in a pause", daily, Pause{"2026-12-28", ""}, []string{"2026-12-29"}, true, false, 100},
		{"nothing expected", daily, Pause{"2026-12-01", ""}, nil, true, false, -1},
		{"weekly, still open", weekly, Pause{"2026-12-29", ""}, []string{"2026-12-28"}, true, false, -1},
		{"weekly, enough for the days before", weekly, Pause{"2026-12-24", ""}, []string{"2026-12-21", "2026-12-22"}, true, false, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := map[string]int{}
			for _, d := range tt.entries {
				entries[d] = 1
			}
			s := Compute(tt.rules, []Pause{tt.pause}, entries, "2026-12-28", "2026-12-30")
			if s.Paused != tt.paused || s.Due != tt.due || s.Rate != tt.rate {
				t.Errorf("paused %v, due %v, rate %d, want %v, %v, %d", s.Paused, s.Due, s.Rate, tt.paused, tt.due, tt.rate)
			}
		})
	}
}

func TestCalendarEdges(t *testing.T) {
	daily := []Rule{{Kind: "daily", Target: 1}}
	tests := []struct {
		name    string
		rules   []Rule
		entries []string
		start   string
		today   string
		current int
	}{
		{"across a leap day", daily, []string{"2024-02-28", "2024-02-29", "2024-03-01"}, "2024-02-28", "2024-03-01", 3},
		{"a missed leap day breaks it", daily, []string{"2024-02-28", "2024-03-01"}, "2024-02-28", "2024-03-01", 1},
		{"across New Year", daily, []string{"2026-12-31", "2027-01-01"}, "2026-12-31", "2027-01-01", 2},
		{
			"a week across New Year",
			[]Rule{{Kind: "weekly", Times: 2, Target: 1}},
			[]string{"2026-12-31", "2027-01-01"},
			"2026-12-28", "2027-01-02", 1,
		},
		{
			"only Sundays",
			[]Rule{{Kind: "weekdays", Weekdays: 1 << 6, Target: 1}},
			[]string{"2026-12-13", "2026-12-20", "2026-12-27"},
			"2026-12-13", "2026-12-30", 3,
		},
		{
			"weekly goal still open on Sunday evening",
			[]Rule{{Kind: "weekly", Times: 2, Target: 1}},
			[]string{"2026-12-14", "2026-12-15", "2026-12-21"},
			"2026-12-14", "2026-12-27", 1,
		},
		{
			"weekly goal missed by Monday",
			[]Rule{{Kind: "weekly", Times: 2, Target: 1}},
			[]string{"2026-12-14", "2026-12-15", "2026-12-21"},
			"2026-12-14", "2026-12-28", 0,
		},
		{"entries after today are ignored", daily, []string{"2026-12-29", "2026-12-30", "2026-12-31"}, "2026-12-29", "2026-12-30", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := map[string]int{}
			for _, d := range tt.entries {
				entries[d] = 1
			}
			if s := Compute(tt.rules, nil, entries, tt.start, tt.today); s.Current != tt.current {
				t.Errorf("current %d, want %d", s.Current, tt.current)
			}
		})
	}
}

// Checks rules that must hold for any history, not just the examples above.
func FuzzCompute(f *testing.F) {
	f.Add(uint64(0b1011011), uint8(0), uint8(3), uint8(10), uint8(5))
	f.Add(^uint64(0), uint8(1), uint8(127), uint8(40), uint8(0))
	f.Add(uint64(0xF0F0F0F0), uint8(2), uint8(2), uint8(20), uint8(30))
	f.Fuzz(func(t *testing.T, history uint64, kind, schedule, pauseStart, pauseDays uint8) {
		first := time.Date(2026, 10, 28, 0, 0, 0, 0, time.UTC)
		day := func(i int) string { return first.AddDate(0, 0, i).Format(DayFormat) }
		r := Rule{Kind: []string{"daily", "weekdays", "weekly"}[kind%3], Weekdays: 1 + int(schedule)%127, Times: 1 + int(schedule)%7, Target: 1}
		entries := map[string]int{}
		for i := range 64 {
			if history>>i&1 == 1 {
				entries[day(i)] = 1
			}
		}
		today := day(63)
		s := Compute([]Rule{r}, nil, entries, day(0), today)
		if s.Current < 0 || s.Current > s.Longest || s.Longest > s.Total || s.Total != len(entries) || s.Rate < -1 || s.Rate > 100 {
			t.Fatalf("impossible stats %+v", s)
		}

		// A pause can only protect a streak, never shorten it.
		start := int(pauseStart) % 64
		pause := Pause{day(start), day(start + int(pauseDays)%64)}
		if p := Compute([]Rule{r}, []Pause{pause}, entries, day(0), today); p.Current < s.Current || p.Longest < s.Longest {
			t.Fatalf("pause %v: streaks %d/%d, without it %d/%d", pause, p.Current, p.Longest, s.Current, s.Longest)
		}

		if p := Compute([]Rule{r}, []Pause{pause}, entries, day(0), today); p.Rate >= 0 && p.Rate < s.Rate {
			t.Fatalf("pause %v: rate %d, without it %d", pause, p.Rate, s.Rate)
		}

		// The day of a milestone is the first one on which the streak was that long.
		for _, m := range Compute([]Rule{r}, []Pause{pause}, entries, day(0), today).Milestones {
			on := Compute([]Rule{r}, []Pause{pause}, entries, day(0), m.Day)
			before := Compute([]Rule{r}, []Pause{pause}, entries, day(0), AddDays(m.Day, -1))
			if on.MilestoneToday != m.Count || on.Current != m.Count || before.Longest >= m.Count {
				t.Fatalf("milestone %v: %+v, the day before %+v", m, on, before)
			}
		}

		// Doing the habit today can only help.
		entries[today] = 1
		if d := Compute([]Rule{r}, nil, entries, day(0), today); d.Current < s.Current {
			t.Fatalf("logging today shortened the streak from %d to %d", s.Current, d.Current)
		}
	})
}

func TestChange(t *testing.T) {
	one := Rule{From: "2000-01-01", Kind: "weekly", Times: 1, Target: 1}
	two := Rule{Kind: "weekly", Times: 2, Target: 1}
	changed := Change([]Rule{one}, two, "2026-12-23")
	if len(changed) != 2 || changed[1].From != "2026-12-23" {
		t.Fatalf("rules %v", changed)
	}
	if again := Change(changed, Rule{Kind: "daily", Target: 1}, "2026-12-23"); len(again) != 2 || again[1].Kind != "daily" {
		t.Errorf("a second change on the same day must replace the first: %v", again)
	}
	back := Change(changed, Rule{Kind: "weekly", Times: 1, Target: 1}, "2026-12-23")
	if len(back) != 1 || back[0] != one {
		t.Errorf("changing back must leave no trace: %v", back)
	}
	entries := map[string]int{"2026-12-08": 1, "2026-12-15": 1}
	if s := Compute(back, nil, entries, "2026-12-08", "2026-12-30"); s.Current != 0 {
		t.Errorf("streak %d although the week of 2026-12-21 was missed", s.Current)
	}
}

func TestWeeklyRate(t *testing.T) {
	last, _ := time.Parse(DayFormat, "2026-12-30") // a Wednesday
	history := func(keep func(time.Time) bool) map[string]int {
		entries := map[string]int{}
		for i := 1; i < 210; i++ {
			if d := last.AddDate(0, 0, -i); keep(d) {
				entries[d.Format(DayFormat)] = 1
			}
		}
		return entries
	}
	sundays := func(d time.Time) bool { return d.Weekday() == time.Sunday }
	for _, tt := range []struct {
		name  string
		times int
		keep  func(time.Time) bool
		want  int
	}{
		{"every Sunday, once per week", 1, sundays, 100},
		{"every day, 7 times per week", 7, func(time.Time) bool { return true }, 100},
		{"half the goal", 2, sundays, 50},
		// Nov 30 meets the goal of its week, which covers 6 of the 27 days before the open week.
		{"more than the goal does not make up for anything", 1, func(d time.Time) bool { return d.Month() == time.November }, 22},
		{"nothing", 1, func(time.Time) bool { return false }, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := Compute([]Rule{{Kind: "weekly", Times: tt.times, Target: 1}}, nil, history(tt.keep), "2026-06-01", "2026-12-30")
			if s.Rate != tt.want {
				t.Errorf("rate %d, want %d", s.Rate, tt.want)
			}
		})
	}
}

// Two weekly parts in one week must not count the first one twice.
func TestWeeklyTwiceInOneWeek(t *testing.T) {
	weekly := func(from string) Rule { return Rule{From: from, Kind: "weekly", Times: 2, Target: 1} }
	daily := func(from string) Rule { return Rule{From: from, Kind: "daily", Target: 1} }
	entries := map[string]int{}
	for _, d := range []string{"07", "08", "09", "10", "11", "12", "13"} {
		entries["2026-12-"+d] = 1
	}
	rules := []Rule{weekly("2026-12-07"), daily("2026-12-09"), weekly("2026-12-11"), daily("2026-12-14")}
	if s := Compute(rules, nil, entries, "2026-12-07", "2026-12-14"); s.Current != 7 || s.Longest != 7 || s.Rate != 100 {
		t.Errorf("current %d, longest %d, rate %d, want 7, 7, 100", s.Current, s.Longest, s.Rate)
	}
}
