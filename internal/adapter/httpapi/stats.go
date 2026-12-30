package httpapi

import (
	"strconv"

	"habit-tracker/internal/domain"
)

// getStats covers the rolling year, or a calendar year with `?year=`.
func getStats(c *request) (any, error) {
	year := 0
	if y := c.r.URL.Query().Get("year"); y != "" {
		var err error
		if year, err = strconv.Atoi(y); err != nil || year == 0 {
			return nil, domain.ErrInvalid
		}
	}
	s, err := c.app.Statistics(c.r.Context(), c.actor, year)
	days := make(map[string]shareJSON, len(s.Days))
	for d, v := range s.Days {
		days[d] = shareJSON(v)
	}
	return statsJSON{days, toShares(s.Weekdays), s.FirstDay}, err
}
