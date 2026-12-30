package httpapi

import "testing"

func TestStatsYear(t *testing.T) {
	c, _ := newServer(t).signup("admin")
	for _, year := range []string{"abc", "0", "1999", "9999"} {
		c.call(400, "GET", "/stats?year="+year, nil)
	}
	c.call(200, "GET", "/stats?year=2025", nil)
}
