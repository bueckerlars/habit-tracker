package streak

import "testing"

// Today is 2026-12-30, so the days of the rate that are over are December 1 to 29.
func TestQuit(t *testing.T) {
	const today = "2026-12-30"
	tests := []struct {
		name                         string
		start                        string
		relapses                     []string
		pauses                       []Pause
		current, longest, total, pct int
		since                        string
	}{
		{"first day", today, nil, nil, 0, 0, 0, -1, today},
		{"relapse on the first day", today, []string{today}, nil, 0, 0, 0, -1, today},
		{"second day", "2026-12-29", nil, nil, 1, 1, 1, 100, "2026-12-29"},
		{"relapse on the first day, two days later", "2026-12-28", []string{"2026-12-28"}, nil, 1, 1, 1, 50, "2026-12-28"},
		{"no relapse", "2026-12-20", nil, nil, 10, 10, 10, 100, "2026-12-20"},
		{"relapse today", "2026-12-20", []string{today}, nil, 0, 10, 10, 100, "2026-12-20"},
		{"relapse yesterday", "2026-12-20", []string{"2026-12-29"}, nil, 0, 9, 9, 90, "2026-12-20"},
		{"relapse the day before yesterday", "2026-12-20", []string{"2026-12-28"}, nil, 1, 8, 9, 90, "2026-12-20"},
		{"two relapses in a row", "2026-12-20", []string{"2026-12-24", "2026-12-25"}, nil, 4, 4, 8, 80, "2026-12-20"},
		{"the last relapse was before the start", "2026-12-28", []string{"2026-12-19"}, nil, 10, 10, 10, 91, "2026-12-19"},
		{"the start is before the last 30 days", "2026-01-01", []string{"2026-11-30"}, nil, 29, 333, 362, 100, "2026-01-01"},
		{"relapse on the first day of the last 30", "2026-01-01", []string{"2026-12-01"}, nil, 28, 334, 362, 97, "2026-01-01"},
		{"entries after today are ignored", "2026-12-28", []string{"2026-12-31"}, nil, 2, 2, 2, 100, "2026-12-28"},
		{"the start is after today", "2026-12-31", nil, nil, 0, 0, 0, -1, today},
		{"across a leap day", "2024-02-28", []string{"2024-03-02"}, nil, 1032, 1032, 1035, 100, "2024-02-28"},

		{"archived in between", "2026-12-20", nil, []Pause{{"2026-12-22", "2026-12-27"}}, 5, 5, 5, 100, "2026-12-20"},
		{"in the archive since a week", "2026-12-20", nil, []Pause{{"2026-12-23", ""}}, 3, 3, 3, 100, "2026-12-20"},
		{"archived today", "2026-12-20", nil, []Pause{{today, ""}}, 10, 10, 10, 100, "2026-12-20"},
		{"restored today", "2026-12-20", nil, []Pause{{"2026-12-23", today}}, 3, 3, 3, 100, "2026-12-20"},
		{"archived all the time", "2026-12-20", nil, []Pause{{"2026-12-20", ""}}, 0, 0, 0, -1, "2026-12-20"},
		{"a relapse on the day of archiving resets", "2026-12-20", []string{"2026-12-24"}, []Pause{{"2026-12-24", "2026-12-28"}}, 2, 4, 6, 86, "2026-12-20"},
		{"overlapping pauses", "2026-12-20", nil, []Pause{{"2026-12-22", "2026-12-26"}, {"2026-12-24", "2026-12-28"}}, 4, 4, 4, 100, "2026-12-20"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := map[string]int{}
			for _, d := range tt.relapses {
				entries[d] = 1
			}
			s := Compute([]Rule{{Kind: "quit", Target: 1}}, tt.pauses, entries, tt.start, today)
			if s.Current != tt.current || s.Longest != tt.longest || s.Total != tt.total || s.Rate != tt.pct || s.Since != tt.since {
				t.Errorf("current %d, longest %d, total %d, rate %d, since %s, want %d, %d, %d, %d, %s",
					s.Current, s.Longest, s.Total, s.Rate, s.Since, tt.current, tt.longest, tt.total, tt.pct, tt.since)
			}
			if s.Due || s.DoneToday || s.Paused || s.WeekDone != 0 {
				t.Errorf("nothing is ever due or done: %+v", s)
			}
			for d, v := range s.Days {
				if d > today || v != (Day{Count: 1}) {
					t.Errorf("%s: %+v", d, v)
				}
			}
		})
	}
}
