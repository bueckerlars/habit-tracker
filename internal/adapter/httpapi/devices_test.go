package httpapi

import (
	"fmt"
	"strings"
	"testing"
)

func TestDevices(t *testing.T) {
	laptop, _ := newServer(t).signup("admin")
	phone := &client{t: t, h: laptop.h}
	phone.call(200, "POST", "/login", obj{"username": "admin", "password": "password1"})
	list := laptop.call(200, "GET", "/me/sessions", nil)["list"].([]any)
	if len(list) != 2 || list[0].(obj)["current"] != true || list[1].(obj)["current"] != false {
		t.Fatalf("got %v", list)
	}
	laptop.call(200, "DELETE", fmt.Sprintf("/me/sessions/%d", id(list[1].(obj))), nil)
	phone.call(401, "GET", "/habits", nil)

	phone.call(200, "POST", "/login", obj{"username": "admin", "password": "password1"})
	copied := &client{t: t, h: laptop.h, cookie: laptop.cookie}
	laptop.call(200, "DELETE", "/me/sessions", nil) // comes with a new cookie
	phone.call(401, "GET", "/habits", nil)
	copied.call(401, "GET", "/habits", nil)
	if list := laptop.call(200, "GET", "/me/sessions", nil)["list"]; length(list) != 1 {
		t.Errorf("got %v", list)
	}
}

func TestParseUserAgent(t *testing.T) {
	const (
		windows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"
		android = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) "
		iPhone  = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) "
	)
	for userAgent, want := range map[string]string{
		windows:                  "Chrome/Windows",
		windows + " Edg/143.0.0": "Edge/Windows",
		windows + " OPR/125.0":   "Opera/Windows",
		android + "Chrome/143.0.0.0 Mobile Safari/537.36":                                                                       "Chrome/Android",
		android + "SamsungBrowser/29.0 Chrome/136.0.0.0 Mobile Safari/537.36":                                                   "Samsung Internet/Android",
		android + "Chrome/143.0.0.0 Mobile Safari/537.36 EdgA/143.0":                                                            "Edge/Android",
		iPhone + "Version/26.0 Mobile/15E148 Safari/604.1":                                                                      "Safari/iPhone",
		iPhone + "CriOS/143.0 Mobile/15E148 Safari/604.1":                                                                       "Chrome/iPhone",
		iPhone + "FxiOS/146.0 Mobile/15E148 Safari/604.1":                                                                       "Firefox/iPhone",
		iPhone + "Version/26.0 EdgiOS/143.0 Mobile/15E148 Safari/604.1":                                                         "Edge/iPhone",
		iPhone + "Mobile/15E148":                                                                                                "/iPhone", // from the home screen
		"Mozilla/5.0 (iPad; CPU OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/604.1":      "Safari/iPad",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15": "Safari/macOS",
		"Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0":                                                "Firefox/Linux",
		"Mozilla/5.0 (Android 16; Mobile; rv:146.0) Gecko/146.0 Firefox/146.0":                                                  "Firefox/Android",
		"curl/8.7.1": "/",
		"":           "/",
	} {
		browser, system := parseUserAgent(userAgent)
		if got := strings.Join([]string{browser, system}, "/"); got != want {
			t.Errorf("%s: got %s, want %s", userAgent, got, want)
		}
	}
}
