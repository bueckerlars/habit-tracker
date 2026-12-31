package streak

import (
	"slices"
	"testing"
	"time"
)

// 2026-11-02 and 2026-12-28 are Mondays.
func TestMilestones(t *testing.T) {
	daily := Rule{Kind: "daily", Target: 1}
	weekly := Rule{Kind: "weekly", Times: 2, Target: 1}
	quit := Rule{Kind: "quit", Target: 1}
	from := func(day string, r Rule) Rule { r.From = day; return r }
	span := func(first, last string) (days []string) {
		for d := first; d <= last; d = AddDays(d, 1) {
			days = append(days, d)
		}
		return
	}
	first4 := []string{"2026-11-03", "2026-11-05", "2026-11-10", "2026-11-12", "2026-11-17", "2026-11-19", "2026-11-24", "2026-11-26"}
	tests := []struct {
		name    string
		rules   []Rule
		pauses  []Pause
		entries []string
		start   string
		today   string
		want    []Milestone
		next    int
		now     int // reached today
	}{
		{"nothing", []Rule{daily}, nil, nil, "2026-11-02", "2026-12-30", nil, 7, 0},
		{"one short", []Rule{daily}, nil, span("2026-11-02", "2026-11-07"), "2026-11-02", "2026-11-08", nil, 7, 0},
		{"today", []Rule{daily}, nil, span("2026-11-02", "2026-11-08"), "2026-11-02", "2026-11-08", []Milestone{{7, "2026-11-08"}}, 30, 7},
		{"yesterday", []Rule{daily}, nil, span("2026-11-02", "2026-11-08"), "2026-11-02", "2026-11-09", []Milestone{{7, "2026-11-08"}}, 30, 0},
		{
			"every further 365 days",
			[]Rule{daily},
			nil, span("2024-12-31", "2026-12-30"), "2024-12-31", "2026-12-30",
			[]Milestone{{7, "2025-01-06"}, {30, "2025-01-29"}, {100, "2025-04-09"}, {365, "2025-12-30"}, {730, "2026-12-30"}},
			1095, 730,
		},
		{
			"only full counts",
			[]Rule{{Kind: "daily", Target: 2}},
			nil, span("2026-11-02", "2026-11-08"), "2026-11-02", "2026-11-08",
			nil, 7, 0,
		},
		{
			"only scheduled days",
			[]Rule{{Kind: "weekdays", Weekdays: 0b10101, Target: 1}},
			nil, span("2026-11-02", "2026-11-17"), "2026-11-02", "2026-11-17",
			[]Milestone{{7, "2026-11-16"}},
			30, 0,
		},
		{
			"lost and not reached again",
			[]Rule{daily},
			nil, append(span("2026-11-02", "2026-11-08"), span("2026-12-25", "2026-12-30")...), "2026-11-02", "2026-12-30",
			[]Milestone{{7, "2026-11-08"}},
			30, 0,
		},
		{
			"lost and reached again today",
			[]Rule{daily},
			nil, append(span("2026-11-02", "2026-11-08"), span("2026-12-24", "2026-12-30")...), "2026-11-02", "2026-12-30",
			[]Milestone{{7, "2026-11-08"}},
			30, 7,
		},
		{
			"across a break",
			[]Rule{daily},
			[]Pause{{"2026-11-06", "2026-11-12"}},
			append(span("2026-11-02", "2026-11-05"), span("2026-11-12", "2026-11-14")...), "2026-11-02", "2026-12-30",
			[]Milestone{{7, "2026-11-14"}},
			30, 0,
		},
		{
			"on a break",
			[]Rule{daily},
			[]Pause{{"2026-11-06", "2026-11-12"}},
			span("2026-11-02", "2026-11-08"), "2026-11-02", "2026-12-30",
			[]Milestone{{7, "2026-11-08"}},
			30, 0,
		},
		{
			"in the archive",
			[]Rule{daily},
			[]Pause{{"2026-11-10", ""}},
			span("2026-11-02", "2026-11-09"), "2026-11-02", "2026-12-30",
			[]Milestone{{7, "2026-11-08"}},
			30, 0,
		},

		{"weekly on the day that met the goal", []Rule{weekly}, nil, first4, "2026-11-02", "2026-12-30", []Milestone{{4, "2026-11-26"}}, 12, 0},
		{"weekly today", []Rule{weekly}, nil, first4, "2026-11-02", "2026-11-26", []Milestone{{4, "2026-11-26"}}, 12, 4},
		{"weekly, once more in the same week", []Rule{weekly}, nil, append(first4, "2026-11-27"), "2026-11-02", "2026-11-27", []Milestone{{4, "2026-11-26"}}, 12, 0},
		{
			"weekly, goal raised after it was met",
			[]Rule{weekly, {From: "2026-11-27", Kind: "weekly", Times: 3, Target: 1}},
			nil, append(first4, "2026-11-28"), "2026-11-02", "2026-12-30",
			[]Milestone{{4, "2026-11-28"}},
			12, 0,
		},
		{
			"weekly across a break",
			[]Rule{weekly},
			[]Pause{{"2026-11-23", "2026-12-07"}},
			append(first4[:6:6], "2026-12-08", "2026-12-10"), "2026-11-02", "2026-12-30",
			[]Milestone{{4, "2026-12-10"}},
			12, 0,
		},
		{
			"daily to weekly: in weeks, also from before",
			[]Rule{daily, from("2026-11-30", weekly)},
			nil, span("2026-11-02", "2026-11-30"), "2026-11-02", "2026-11-30",
			[]Milestone{{4, "2026-11-23"}},
			12, 0,
		},
		{
			"weekly to daily: in days, also from before",
			[]Rule{weekly, from("2026-11-30", daily)},
			nil, first4, "2026-11-02", "2026-11-30",
			[]Milestone{{7, "2026-11-26"}},
			30, 0,
		},
		{
			"weekly to daily: reached after the change",
			[]Rule{weekly, from("2026-11-23", daily)},
			nil, append(first4[:6:6], "2026-11-23"), "2026-11-02", "2026-11-23",
			[]Milestone{{7, "2026-11-23"}},
			30, 7,
		},

		{"quit: once the day is over", []Rule{quit}, nil, nil, "2026-12-23", "2026-12-30", []Milestone{{7, "2026-12-30"}}, 30, 7},
		{"quit: not before", []Rule{quit}, nil, nil, "2026-12-24", "2026-12-30", nil, 7, 0},
		{"quit: relapse on the day it is reached", []Rule{quit}, nil, []string{"2026-12-30"}, "2026-12-23", "2026-12-30", []Milestone{{7, "2026-12-30"}}, 30, 0},
		{"quit: reached again", []Rule{quit}, nil, []string{"2026-12-22"}, "2026-12-01", "2026-12-30", []Milestone{{7, "2026-12-08"}}, 30, 7},
		{"quit: across the archive", []Rule{quit}, []Pause{{"2026-12-05", "2026-12-20"}}, nil, "2026-12-01", "2026-12-30", []Milestone{{7, "2026-12-23"}}, 30, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := map[string]int{}
			for _, d := range tt.entries {
				entries[d] = 1
			}
			s := Compute(tt.rules, tt.pauses, entries, tt.start, tt.today)
			if !slices.Equal(s.Milestones, tt.want) || s.NextMilestones[0] != tt.next || s.MilestoneToday != tt.now {
				t.Errorf("%v, next %d, today %d, want %v, %d, %d", s.Milestones, s.NextMilestones[0], s.MilestoneToday, tt.want, tt.next, tt.now)
			}
		})
	}
}

func TestUpcomingMilestones(t *testing.T) {
	for _, tt := range []struct {
		milestones []int
		length     int
		want       []int
	}{
		{dayMilestones, 0, []int{7, 30, 100, 365}},
		{dayMilestones, 30, []int{100, 365, 730, 1095}},
		{weekMilestones, 60, []int{104, 156, 208, 260}},
	} {
		r := newRun(tt.milestones)
		r.extend(tt.length, time.Time{})
		if got := r.upcoming(); !slices.Equal(got, tt.want) {
			t.Errorf("after %d: %v, want %v", tt.length, got, tt.want)
		}
	}
}
