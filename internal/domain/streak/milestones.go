package streak

import "time"

// Milestone is a length of a streak and the day on which one was that long for the first time.
type Milestone struct {
	Count int
	Day   string
}

// The last one repeats.
var (
	dayMilestones  = []int{7, 30, 100, 365}
	weekMilestones = []int{4, 12, 26, 52}
)

func milestoneAfter(milestones []int, n int) int {
	for _, m := range milestones {
		if m > n {
			return m
		}
	}
	last := milestones[len(milestones)-1]
	return (n/last + 1) * last
}

// run is the current streak in one unit, and what the ones up to now have reached.
type run struct {
	milestones      []int
	length, longest int
	extended        time.Time // last day that made it longer
	reached         []Milestone
	next            int
}

func newRun(milestones []int) run { return run{milestones: milestones, next: milestones[0]} }

func (r *run) extend(n int, day time.Time) {
	r.length += n
	r.longest = max(r.longest, r.length)
	r.extended = day
	for r.next <= r.length {
		r.reached = append(r.reached, Milestone{r.next, day.Format(DayFormat)})
		r.next = milestoneAfter(r.milestones, r.next)
	}
}

func (r *run) upcoming() []int {
	next := []int{r.next}
	for len(next) < 4 {
		next = append(next, milestoneAfter(r.milestones, next[len(next)-1]))
	}
	return next
}

func (r *run) addTo(s *Stats, today time.Time) {
	s.Current, s.Longest, s.Milestones, s.NextMilestones = r.length, r.longest, r.reached, r.upcoming()
	if r.length > 0 && r.extended.Equal(today) && milestoneAfter(r.milestones, r.length-1) == r.length {
		s.MilestoneToday = r.length
	}
}
