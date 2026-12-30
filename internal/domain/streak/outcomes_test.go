package streak

import "testing"

// Letters per day: x = done, - = missed, o = still open, . = does not count.
func TestOutcomes(t *testing.T) {
	daily := []Rule{{From: "2000-01-01", Kind: "daily", Target: 2}}
	weekend := Rule{From: "2026-12-26", Kind: "weekdays", Weekdays: 0b1100000, Target: 1}
	weekly := []Rule{{From: "2000-01-01", Kind: "weekly", Times: 2, Target: 1}}
	quit := []Rule{{From: "2000-01-01", Kind: "quit", Target: 1}}
	break24 := []Pause{{"2026-12-24", "2026-12-26"}}
	for name, c := range map[string]struct {
		rules             []Rule
		pauses            []Pause
		entries           map[string]int
		start, from, want string
	}{ // today is Wednesday, 2026-12-30
		"daily":                {daily, nil, map[string]int{"2026-12-27": 2, "2026-12-28": 1}, "2026-12-26", "2026-01-01", "-x--o"},
		"done today":           {daily, nil, map[string]int{"2026-12-30": 2}, "2026-12-29", "2026-01-01", "-x"},
		"entry before start":   {daily, nil, map[string]int{"2026-12-28": 2}, "2026-12-30", "2026-01-01", "x-o"},
		"only a part":          {daily, nil, nil, "2026-01-01", "2026-12-28", "--o"},
		"break":                {daily, break24, map[string]int{"2026-12-25": 2}, "2026-12-23", "2026-01-01", "-.x----o"},
		"daily, then weekend":  {append(daily[:1:1], weekend), nil, nil, "2026-12-24", "2026-01-01", "----..."},
		"weekly":               {weekly, nil, map[string]int{"2026-12-28": 1}, "2026-12-27", "2026-01-01", ".x.."},
		"quit":                 {quit, break24, map[string]int{"2026-12-25": 1, "2026-12-28": 1}, "2026-12-23", "2026-01-01", "x.-xx-x."},
		"quit, relapse today":  {quit, nil, map[string]int{"2026-12-30": 1}, "2026-12-29", "2026-01-01", "x-"},
		"starts in the future": {daily, nil, nil, "2026-12-31", "2026-01-01", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := ""
			for o := range Outcomes(c.rules, c.pauses, c.entries, c.start, c.from, "2026-12-31", "2026-12-30") {
				switch {
				case o.Done:
					got += "x"
				case o.Counts:
					got += "-"
				case o.Open:
					got += "o"
				default:
					got += "."
				}
			}
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
