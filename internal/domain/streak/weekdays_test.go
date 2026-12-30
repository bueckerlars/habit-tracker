package streak

import (
	"slices"
	"testing"
)

func TestHabitByWeekday(t *testing.T) {
	// Today is Wednesday, 2026-12-30. The 4 weeks before start on Wednesday, 2026-12-02.
	daily := Rule{Kind: "daily", Target: 1}
	weekend := Rule{Kind: "weekdays", Weekdays: 0b1100000, Target: 1}
	weekly := Rule{Kind: "weekly", Times: 2, Target: 1}
	quit := Rule{Kind: "quit", Target: 1}
	for name, c := range map[string]struct {
		rule    Rule
		pauses  []Pause
		entries map[string]int
		start   string
		want    []Share
	}{
		"daily":            {daily, nil, map[string]int{"2026-12-07": 1, "2026-12-14": 1, "2026-12-15": 1}, "2026-12-02", []Share{{2, 4}, {1, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}}},
		"a day too short":  {daily, nil, nil, "2026-12-03", nil},
		"break":            {daily, []Pause{{"2026-12-07", "2026-12-09"}}, map[string]int{"2026-12-08": 1}, "2026-12-02", []Share{{0, 3}, {1, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}}},
		"weekend":          {weekend, nil, map[string]int{"2026-12-05": 1, "2026-11-23": 1}, "2026-12-02", []Share{{1, 1}, {}, {}, {}, {}, {1, 5}, {0, 5}}},
		"weekly":           {weekly, nil, map[string]int{"2026-11-30": 1, "2026-12-07": 1, "2026-12-30": 1}, "2026-11-30", []Share{{2, 3}, {0, 3}, {1, 3}, {0, 3}, {0, 3}, {0, 3}, {0, 3}}},
		"weekly, not done": {weekly, nil, nil, "2026-01-01", nil},
		"quit":             {quit, nil, map[string]int{"2026-12-05": 3, "2026-12-12": 1, "2026-12-30": 1}, "2026-12-02", []Share{{0, 3}, {0, 3}, {1, 3}, {0, 3}, {0, 3}, {2, 3}, {0, 3}}},
		"quit, no relapse": {quit, nil, nil, "2026-01-01", nil},
		"in the archive":   {daily, []Pause{{Start: "2026-12-10"}}, nil, "2026-12-02", nil},
	} {
		t.Run(name, func(t *testing.T) {
			today := "2026-12-30"
			got := HabitByWeekday(c.rule, Outcomes([]Rule{c.rule}, c.pauses, c.entries, c.start, YearStart(today), today, today))
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestYearStart(t *testing.T) {
	for today, want := range map[string]string{"2026-12-30": "2025-12-29", "2026-12-28": "2025-12-29", "2026-12-27": "2025-12-22"} {
		if got := YearStart(today); got != want {
			t.Errorf("%s: got %s, want %s", today, got, want)
		}
	}
}
