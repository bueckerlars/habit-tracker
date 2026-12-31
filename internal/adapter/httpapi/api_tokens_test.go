package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"habit-tracker/internal/domain/streak"
)

// newAPIToken returns the token with its Authorization header.
func (c *client) newAPIToken(name string, canLog bool) (token string, header []string) {
	c.t.Helper()
	token = c.call(200, "POST", "/me/tokens", obj{"name": name, "can_log": canLog, "password": "password1"})["token"].(string)
	return token, []string{"Authorization", "Bearer " + token}
}

// v1 sends a request without a cookie and fails the test unless the status matches.
func (c *client) v1(status int, method, path, body string, header ...string) obj {
	c.t.Helper()
	w := (&client{t: c.t, h: c.h}).raw(method, "/api/v1"+path, body, header...)
	if w.Code != status {
		c.t.Fatalf("%s %s %s: status %d, want %d: %s", method, path, body, w.Code, status, w.Body)
	}
	if h := w.Header(); h.Get("Set-Cookie") != "" || h.Get("Access-Control-Allow-Origin") != "" {
		c.t.Errorf("%s %s: headers %v", method, path, h)
	}
	if (status == 401) != (w.Header().Get("WWW-Authenticate") != "") {
		c.t.Errorf("%s %s: status %d with WWW-Authenticate %q", method, path, status, w.Header().Get("WWW-Authenticate"))
	}
	var out any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		c.t.Fatal(err)
	}
	if m, ok := out.(obj); ok {
		return m
	}
	return obj{"list": out}
}

// routes returns method and path of everything registered in server.go, with values for the placeholders.
func routes(t *testing.T, habitID string) (session, tokens [][2]string) {
	source, err := os.ReadFile("server.go") // http.ServeMux cannot list its patterns
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`"([A-Z]+) (/api/[^"]+)"`).FindAllStringSubmatch(string(source), -1) {
		path := strings.ReplaceAll(m[2], "{day}", day0(0))
		if strings.HasPrefix(path, "/api/v1/") {
			path = strings.ReplaceAll(path, "{id}", habitID)
			tokens = append(tokens, [2]string{m[1], path})
		} else {
			path = regexp.MustCompile(`\{\w+\}`).ReplaceAllString(path, "1")
			session = append(session, [2]string{m[1], path})
		}
	}
	if len(session) < 80 || len(tokens) != 4 {
		t.Fatalf("found %d and %d routes", len(session), len(tokens))
	}
	return
}

func TestAPITokensOpenOnlyTheirOwnRoutes(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	habitID := hid(u.call(200, "POST", "/habits", running))
	token, header := u.newAPIToken("Test", true)
	stranger := &client{t: t, h: u.h}
	session, tokens := routes(t, habitID)

	// These need no login, so a token must make no difference to them.
	public := map[string]bool{
		"GET /api/status": true, "POST /api/register": true, "POST /api/login": true, "POST /api/login/passkey": true,
		"POST /api/login/passkey/1": true, "POST /api/logout": true, "POST /api/reset": true,
	}
	for _, r := range session {
		method, path := r[0], r[1]
		with, without := stranger.raw(method, path, "{}", header...), stranger.raw(method, path, "{}")
		if public[method+" "+path] {
			if with.Code != without.Code || path != "/api/login/passkey" && with.Body.String() != without.Body.String() {
				t.Errorf("%s %s: %d %s with a token, %d %s without", method, path, with.Code, with.Body, without.Code, without.Body)
			}
			continue
		}
		if with.Code != 401 || !strings.Contains(with.Body.String(), "login_required") {
			t.Errorf("%s %s with a token: status %d: %s", method, path, with.Code, with.Body)
		}
		if w := stranger.raw(method, path, "{}", "Cookie", cookieName+"="+token); w.Code != 401 {
			t.Errorf("%s %s with a token as cookie: status %d", method, path, w.Code)
		}
		if w := stranger.raw(method, path+"?token="+token+"&access_token="+token, "{}"); w.Code != 401 {
			t.Errorf("%s %s with a token in the address: status %d", method, path, w.Code)
		}
	}

	for _, r := range tokens {
		method, path := r[0], strings.TrimPrefix(r[1], "/api/v1")
		body := `{"count": 1}`
		if method == "POST" {
			body = ""
		}
		u.v1(200, method, path, body, header...)
		if w := u.raw(method, r[1], body); w.Code != 401 || !strings.Contains(w.Body.String(), "invalid_token") {
			t.Errorf("%s %s with a session: status %d: %s", method, path, w.Code, w.Body)
		}
		u.v1(401, method, path, body)
		u.v1(401, method, path+"?token="+token+"&access_token="+token, body)
		u.v1(401, method, path, body, "Cookie", cookieName+"="+token)
		u.v1(401, method, path, body, "Authorization", token)
		u.v1(401, method, path, body, "Authorization", "Basic "+token)
		u.v1(401, method, path, body, "Authorization", "Bearer ")
		u.v1(401, method, path, body, "Authorization", header[1]+"x")
		u.v1(401, method, path, body, "Authorization", "Bearer "+u.cookie.Value)
	}
}

func TestAPITokenPermissionAndEnd(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	u, userID := s.signup("bob")
	habit := hid(u.call(200, "POST", "/habits", running))
	_, reads := u.newAPIToken(" Display ", false)
	_, logs := u.newAPIToken("Button", true)

	path := fmt.Sprintf("/habits/%s", habit)
	for _, r := range [][2]string{{"POST", path + "/log"}, {"PUT", path + "/days/" + day0(0)}} {
		if e := u.v1(403, r[0], r[1], `{"count": 1}`, reads...); e["error"] != "read_only_token" {
			t.Errorf("got %v", e)
		}
	}
	if h := u.v1(200, "GET", path, "", reads...); h["count_today"] != 0.0 {
		t.Errorf("a token that only reads has logged: %v", h)
	}

	list := u.call(200, "GET", "/me/tokens", nil)["list"].([]any)
	first, second := list[0].(obj), list[1].(obj)
	if len(list) != 2 || first["name"] != "Display" || first["can_log"] != false || second["can_log"] != true ||
		first["last_used"] == 0.0 || second["last_used"] != 0.0 || len(first) != 5 {
		t.Errorf("got %v", list)
	}

	// Only the owner can revoke one.
	admin.call(404, "DELETE", fmt.Sprintf("/me/tokens/%d", id(first)), nil)
	u.call(200, "DELETE", fmt.Sprintf("/me/tokens/%d", id(first)), nil)
	u.call(404, "DELETE", fmt.Sprintf("/me/tokens/%d", id(first)), nil)
	u.v1(401, "GET", "/habits", "", reads...)

	// A new password and logging out others keep them, a reset link removes them.
	u.call(200, "PUT", "/me/password", obj{"current": "password1", "new": "password2"})
	u.call(200, "DELETE", "/me/sessions", nil)
	u.v1(200, "GET", "/habits", "", logs...)
	reset := admin.call(200, "POST", fmt.Sprintf("/admin/users/%d/reset", userID), nil)["token"]
	u.call(200, "POST", "/reset", obj{"token": reset, "password": "password1"})
	u.v1(401, "GET", "/habits", "", logs...)
	if n := length(u.call(200, "GET", "/me/tokens", nil)["list"]); n != 0 {
		t.Errorf("%d tokens left after a reset", n)
	}

	_, byUser := u.newAPIToken("Mine", true)
	u.v1(200, "GET", "/habits", "", byUser...)
	u.call(200, "DELETE", "/me", obj{"password": "password1"})
	u.v1(401, "GET", "/habits", "", byUser...)
}

func TestCreatingAPITokens(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	u.call(400, "POST", "/me/tokens", obj{"name": " ", "password": "password1"})
	u.call(400, "POST", "/me/tokens", obj{"name": strings.Repeat("ä", 51), "password": "password1"})
	for range 20 {
		u.newAPIToken(strings.Repeat("ä", 50), false)
	}
	u.call(409, "POST", "/me/tokens", obj{"name": "One more", "password": "password1"})
	for range 10 {
		u.call(403, "POST", "/me/tokens", obj{"name": "Test", "password": "wrong"})
	}
	u.call(429, "POST", "/me/tokens", obj{"name": "Test", "password": "password1"})
	u.call(429, "PUT", "/me/password", obj{"current": "password1", "new": "password2"}) // the same limit
}

func TestLoggingThroughTheAPI(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	water := obj{"name": "Water", "emoji": "💧", "color": "blue", "unit": "ml", "step": 250, "rule": obj{"kind": "daily", "target": 500}}
	path := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", water)))
	_, header := u.newAPIToken("Test", true)

	h := u.v1(200, "POST", path+"/log", "", header...)
	want := obj{
		"id": h["id"], "name": "Water", "emoji": "💧", "unit": "ml", "target": 500.0, "step": 250.0, "schedule": "daily",
		"count_today": 250.0, "done_today": false, "due_today": true, "paused": false, "streak": 0.0, "streak_unit": "days", "week_done": 0.0,
	}
	if fmt.Sprint(h) != fmt.Sprint(want) {
		t.Errorf("got  %v\nwant %v", h, want)
	}
	for _, tt := range []struct {
		status             int
		method, path, body string
		count              float64 // of today, afterwards
	}{
		{200, "POST", "/log", `{"amount": 300}`, 550},
		{200, "POST", "/log", `{"amount": -100}`, 450},
		{200, "POST", "/log", `{"amount": 7, "day": "` + day0(-1) + `"}`, 450},
		{200, "POST", "/log", `{"amount": -9999}`, 0},
		{200, "PUT", "/days/" + day0(0), `{"count": 3}`, 3},
		{400, "PUT", "/days/" + day0(0), `{}`, 3}, // must not delete the entry
		{400, "PUT", "/days/" + day0(0), ``, 3},
		{400, "PUT", "/days/" + day0(0), `{"count": -1}`, 3},
		{400, "PUT", "/days/" + day0(2), `{"count": 1}`, 3},
		{400, "PUT", "/days/today", `{"count": 1}`, 3},
		{400, "POST", "/log", `{"day": "` + day0(2) + `"}`, 3},
		{400, "POST", "/log", `{"amount": 9223372036854775807}`, 3}, // must not overflow
		{400, "POST", "/log", `{"amount": 100000}`, 3},
		{400, "POST", "/log", `{"amount": 1.5}`, 3},
		{400, "POST", "/log", `{"amounts": 5}`, 3},
		{400, "POST", "/log", `{`, 3},
	} {
		u.v1(tt.status, tt.method, path+tt.path, tt.body, header...)
		if got := u.v1(200, "GET", path, "", header...)["count_today"]; got != tt.count {
			t.Fatalf("%s %s %s: count %v, want %v", tt.method, tt.path, tt.body, got, tt.count)
		}
	}

	u.call(200, "POST", path+"/archive", nil)
	if n := length(u.v1(200, "GET", "/habits", "", header...)["list"]); n != 0 {
		t.Errorf("%d habits, the archived one must be left out", n)
	}
	u.v1(404, "GET", path, "", header...)
	u.v1(403, "POST", path+"/log", "", header...)
}

func TestParallelLogsAllCount(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	path := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", running)))
	_, header := u.newAPIToken("Test", true)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if w := (&client{t: t, h: u.h}).raw("POST", "/api/v1"+path+"/log", "", header...); w.Code != 200 {
				t.Errorf("status %d: %s", w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	if h := u.v1(200, "GET", path, "", header...); h["count_today"] != 8.0 {
		t.Errorf("count %v, want 8", h["count_today"])
	}
}

// The date comes from the time zone of the app, and a program must not change that zone.
func TestAPITokensUseTheZoneOfTheApp(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	path := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", running)))
	_, header := u.newAPIToken("Test", true)
	// At any moment, one of these zones is on another day than UTC.
	for _, zone := range []string{"Pacific/Kiritimati", "Etc/GMT+12"} {
		location, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		today := streak.Today(time.Now().In(location))
		u.raw("GET", "/api/habits", "", "X-Today", today, "X-Time-Zone", zone)
		u.v1(200, "POST", path+"/log", "", append(header, "X-Time-Zone", "Europe/Berlin", "X-Today", "2020-01-01")...)
		u.v1(200, "POST", path+"/log", "", header...)
		if w := u.raw("GET", "/api"+path, "", "X-Today", today); !strings.Contains(w.Body.String(), `"`+today+`":{"count":2,`) {
			t.Errorf("%s: want 2 on %s: %s", zone, today, w.Body)
		}
		u.v1(200, "PUT", path+"/days/"+today, `{"count": 0}`, header...)
	}
	if n := length(u.call(200, "GET", "/me/sessions", nil)["list"]); n != 1 {
		t.Errorf("%d sessions, a token must not create any", n)
	}
}

type bodyFunc func([]byte) (int, error)

func (f bodyFunc) Read(p []byte) (int, error) { return f(p) }

func TestRevokingEndsARequestThatWaitsForItsBody(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	habit := hid(u.call(200, "POST", "/habits", running))
	_, header := u.newAPIToken("First", true)
	id := func() any { return u.call(200, "GET", "/me/tokens", nil)["list"].([]any)[0].(obj)["id"] }
	first := id()

	body := strings.NewReader(`{"amount": 1}`)
	r := httptest.NewRequest("POST", "/api/v1/habits/"+habit+"/log", bodyFunc(func(p []byte) (int, error) {
		if body.Len() > 0 {
			u.call(200, "DELETE", fmt.Sprintf("/me/tokens/%v", first), nil)
		}
		return body.Read(p)
	}))
	r.Header.Set(header[0], header[1])
	w := httptest.NewRecorder()
	u.h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Errorf("status %d: %s", w.Code, w.Body)
	}

	u.newAPIToken("Second", true)
	if id() == first {
		t.Error("the id was used again")
	}
}

func TestTheAPIRefusesTextAfterTheBody(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	path := "/habits/" + hid(u.call(200, "POST", "/habits", running)) + "/log"
	_, header := u.newAPIToken("Test", true)
	for _, body := range []string{`{"amount":1}{"amount":5}`, `{"amount":1} x`, `{"amount":1}{}`} {
		u.v1(400, "POST", path, body, header...)
	}
	u.v1(200, "POST", path, "{\"amount\":1}\n", header...)
}
