package httpapi

import (
	"strings"

	"habit-tracker/internal/domain"
)

type deviceJSON struct {
	ID       int64  `json:"id"`
	Browser  string `json:"browser"` // empty if unknown, like the system
	System   string `json:"system"`
	LastUsed int64  `json:"last_used"`
	Current  bool   `json:"current"`
}

func listDevices(c *request) (any, error) {
	devices, err := c.app.Devices(c.r.Context(), c.session)
	return mapAll(devices, func(d domain.Device) deviceJSON {
		browser, system := parseUserAgent(d.UserAgent)
		return deviceJSON{d.ID, browser, system, d.LastUsed, d.SessionID == c.session.ID}
	}), err
}

func logoutDevice(c *request) (any, error) {
	return nil, c.app.LogoutDevice(c.r.Context(), c.session, c.pathID("id"))
}

func logoutOthers(c *request) (any, error) {
	u, err := c.app.LogoutOthers(c.r.Context(), c.session)
	if err != nil {
		return nil, err
	}
	return nil, c.startSession(u)
}

// Browsers also name those they descend from, and Android names Linux, so the first match counts.
var (
	browserMarks = [][2]string{
		{"Edg", "Edge"}, // Edg/, EdgA/ and EdgiOS/
		{"OPR/", "Opera"},
		{"OPT/", "Opera"},
		{"SamsungBrowser/", "Samsung Internet"},
		{"Firefox/", "Firefox"},
		{"FxiOS/", "Firefox"},
		{"Chrome/", "Chrome"},
		{"CriOS/", "Chrome"},
		{"Safari/", "Safari"},
	}
	systemMarks = [][2]string{
		{"iPhone", "iPhone"},
		{"iPad", "iPad"},
		{"Android", "Android"},
		{"Windows", "Windows"},
		{"Macintosh", "macOS"}, // also what Safari on an iPad claims by default
		{"Linux", "Linux"},
	}
)

func parseUserAgent(userAgent string) (browser, system string) {
	find := func(marks [][2]string) string {
		for _, m := range marks {
			if strings.Contains(userAgent, m[0]) {
				return m[1]
			}
		}
		return ""
	}
	return find(browserMarks), find(systemMarks)
}
