package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/adapter/webauthn"
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain/streak"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func newServer(t *testing.T) *client {
	return newServerWith(t, Config{SessionLifetime: time.Hour, SecureCookie: SecureAuto}, nil)
}

func newServerWith(t *testing.T, config Config, push app.Push) *client {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	core, err := app.New(store, bcrypt.Hasher{Cost: 4}, webauthn.Verifier{}, push, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return &client{t: t, h: New(core, app.NewUpdates("v1.2.3"), []byte("test secret"), config, http.NotFoundHandler())}
}

type obj = map[string]any

const testOrigin = "https://example.com" // the host of httptest requests

// call sends a request and fails the test unless the status matches.
func (c *client) call(status int, method, path string, body any) obj {
	c.t.Helper()
	data, _ := json.Marshal(body)
	r := httptest.NewRequest(method, "/api"+path, bytes.NewReader(data))
	r.Header.Set("Origin", testOrigin)
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if w.Code != status {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, status, w.Body)
	}
	for _, k := range w.Result().Cookies() {
		c.cookie = k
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

// signup registers a user and returns their own client and id.
func (c *client) signup(name string) (*client, int) {
	c.t.Helper()
	u := &client{t: c.t, h: c.h}
	return u, id(u.call(200, "POST", "/register", obj{"username": name, "password": "password1"}))
}

func id(o obj) int { return int(o["id"].(float64)) }

func hid(o obj) string { return o["id"].(string) }

func length(v any) int { return len(v.([]any)) }

func day0(offset int) string { return time.Now().UTC().AddDate(0, 0, offset).Format(streak.DayFormat) }

var running = obj{"name": "Run", "emoji": "🏃", "color": "green", "rule": obj{"kind": "daily", "target": 1}}

func TestRegistrationModes(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	s.call(403, "POST", "/register", obj{"username": "bob", "password": "password1"})

	admin.call(200, "PUT", "/admin/mode", obj{"mode": "invite"})
	s.call(400, "POST", "/register", obj{"username": "bob", "password": "password1"})
	token := admin.call(200, "POST", "/admin/invites", nil)["token"]
	// a failed attempt must not use up the invite
	s.call(400, "POST", "/register", obj{"username": "bob", "password": "short", "invite": token})
	bob := &client{t: t, h: s.h}
	if u := bob.call(200, "POST", "/register", obj{"username": "bob", "password": "password1", "invite": token}); u["is_admin"] != false {
		t.Error("second user must not be admin")
	}
	s.call(400, "POST", "/register", obj{"username": "eve", "password": "password1", "invite": token})

	token = admin.call(200, "POST", "/admin/invites", nil)["token"]
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "closed"})
	s.call(403, "POST", "/register", obj{"username": "eve", "password": "password1", "invite": token})

	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	s.call(409, "POST", "/register", obj{"username": "BOB", "password": "password1"})
	s.signup("eve")

	bob.call(403, "GET", "/admin", nil)
	bob.call(403, "PUT", "/admin/mode", obj{"mode": "open"})
	s.call(401, "GET", "/admin", nil)
	s.call(401, "GET", "/habits", nil)
}

func TestSessionsAndPasswords(t *testing.T) {
	s := newServer(t)
	admin, adminID := s.signup("admin")
	other := &client{t: t, h: s.h}
	other.call(200, "POST", "/login", obj{"username": "ADMIN", "password": "password1"})
	if !other.cookie.HttpOnly || other.cookie.SameSite != http.SameSiteStrictMode {
		t.Error("session cookie must be HttpOnly and SameSite=Strict")
	}

	admin.call(403, "PUT", "/me/password", obj{"current": "wrong", "new": "password2"})
	admin.call(200, "PUT", "/me/password", obj{"current": "password1", "new": "password2"})
	admin.call(200, "GET", "/habits", nil)
	other.call(401, "GET", "/habits", nil)

	token := admin.call(200, "POST", fmt.Sprintf("/admin/users/%d/reset", adminID), nil)["token"]
	other.call(200, "POST", "/reset", obj{"token": token, "password": "password3"})
	other.call(400, "POST", "/reset", obj{"token": token, "password": "password4"})
	admin.call(401, "GET", "/habits", nil)

	other.call(409, "PUT", fmt.Sprintf("/admin/users/%d/admin", adminID), obj{"admin": false})
	other.call(409, "DELETE", "/me", obj{"password": "password3"})

	forged := &client{t: t, h: s.h, cookie: &http.Cookie{Name: cookieName, Value: "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIiwidmVyIjozLCJleHAiOjk5OTk5OTk5OTl9."}}
	forged.call(401, "GET", "/habits", nil)

	for range 10 {
		s.call(401, "POST", "/login", obj{"username": "admin", "password": "wrong"})
	}
	s.call(429, "POST", "/login", obj{"username": "admin", "password": "password3"})
}

func TestHabitsArePrivate(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, _ := s.signup("bob")
	path := fmt.Sprintf("/habits/%s", hid(bob.call(200, "POST", "/habits", running)))

	bob.call(200, "PUT", path+"/days/"+day0(-1), obj{"count": 1})
	bob.call(200, "PUT", path+"/days/"+day0(-400), obj{"count": 1})
	if h := bob.call(200, "PUT", path+"/days/"+day0(0), obj{"count": 1}); h["current"] != 2.0 || h["total"] != 3.0 {
		t.Errorf("current %v total %v", h["current"], h["total"])
	}
	bob.call(400, "PUT", path+"/days/"+day0(1), obj{"count": 1})

	admin.call(404, "GET", path, nil)
	admin.call(404, "PUT", path, running)
	admin.call(404, "PUT", path+"/days/"+day0(0), obj{"count": 1})
	admin.call(404, "PUT", path+"/shares", obj{"group_ids": []int{}})
	admin.call(404, "POST", path+"/archive", nil)
	admin.call(404, "DELETE", path, nil)

	bob.call(409, "DELETE", path, nil)
	bob.call(200, "POST", path+"/archive", nil)
	bob.call(403, "PUT", path+"/days/"+day0(0), obj{"count": 0})
	bob.call(200, "POST", path+"/restore", nil)
	if h := bob.call(200, "GET", path, nil); h["current"] != 2.0 {
		t.Errorf("streak after restore: %v", h["current"])
	}
	bob.call(200, "POST", path+"/archive", nil)
	bob.call(200, "DELETE", path, nil)
	bob.call(404, "GET", path, nil)
}

func TestGroups(t *testing.T) {
	s := newServer(t)
	anna, annaID := s.signup("anna")
	anna.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, bobID := s.signup("bob")
	eve, _ := s.signup("eve")

	groupID := id(anna.call(200, "POST", "/groups", obj{"name": "Runners"}))
	group := fmt.Sprintf("/groups/%d", groupID)
	token := anna.call(200, "GET", group, nil)["join_token"].(string)
	bob.call(404, "GET", group, nil)
	bob.call(200, "POST", "/join/"+token, nil)
	if bob.call(200, "GET", group, nil)["join_token"] != nil {
		t.Error("only the owner may see the join link")
	}
	anna.call(200, "POST", group+"/token", nil)
	eve.call(400, "POST", "/join/"+token, nil)

	// sharing
	private := hid(bob.call(200, "POST", "/habits", running))
	if g := anna.call(200, "GET", group, nil); length(g["shared"]) != 0 {
		t.Error("unshared habit is visible")
	}
	view := fmt.Sprintf("%s/habits/%s/%d", group, private, bobID)
	anna.call(404, "GET", view, nil)
	bob.call(200, "PUT", fmt.Sprintf("/habits/%s/shares", private), obj{"group_ids": []int{groupID}})
	anna.call(200, "GET", view, nil)
	eve.call(404, "GET", view, nil)
	anna.call(404, "PUT", fmt.Sprintf("/habits/%s/days/%s", private, day0(0)), obj{"count": 1})
	eveHabit := hid(eve.call(200, "POST", "/habits", running))
	eve.call(404, "PUT", fmt.Sprintf("/habits/%s/shares", eveHabit), obj{"group_ids": []int{groupID}})
	bob.call(200, "POST", fmt.Sprintf("/habits/%s/archive", private), nil)
	anna.call(404, "GET", view, nil)

	// group habits
	bob.call(403, "POST", group+"/habits", running)
	together := fmt.Sprintf("/habits/%s", hid(anna.call(200, "POST", group+"/habits", running)))
	today := together + "/days/" + day0(0)
	bob.call(403, "PUT", today, obj{"count": 1})
	eve.call(404, "POST", together+"/membership", nil)
	bob.call(200, "POST", together+"/membership", nil)
	bob.call(400, "PUT", together+"/days/"+day0(-1), obj{"count": 1})
	bob.call(200, "PUT", today, obj{"count": 1})
	bob.call(403, "PUT", together, running)
	bob.call(403, "POST", together+"/archive", nil)

	// leaving keeps bob's entries as a personal archived habit
	bob.call(403, "DELETE", fmt.Sprintf("%s/members/%d", group, annaID), nil)
	anna.call(409, "DELETE", fmt.Sprintf("%s/members/%d", group, annaID), nil)
	bob.call(200, "DELETE", fmt.Sprintf("%s/members/%d", group, bobID), nil)
	bob.call(404, "GET", group, nil)
	archived := bob.call(200, "GET", "/habits?archived=1", nil)["list"].([]any)
	if len(archived) != 2 {
		t.Fatalf("bob has %d archived habits, want 2", len(archived))
	}
	kept := archived[1].(obj)
	if kept["group_id"] != nil || kept["total"] != 1.0 || kept["can_edit"] != true {
		t.Errorf("kept habit: %v", kept)
	}

	// a deleted owner hands the group to the longest-standing member
	token = anna.call(200, "GET", group, nil)["join_token"].(string)
	bob.call(200, "POST", "/join/"+token, nil)
	eve.call(200, "POST", "/join/"+token, nil)
	anna.call(200, "PUT", fmt.Sprintf("/admin/users/%d/admin", bobID), obj{"admin": true})
	anna.call(200, "DELETE", "/me", obj{"password": "password1"})
	if g := bob.call(200, "GET", group, nil); int(g["owner_id"].(float64)) != bobID || length(g["members"]) != 2 {
		t.Errorf("group after owner deletion: %v", g)
	}

	// deleting the group keeps entries too
	bob.call(200, "POST", together+"/membership", nil)
	bob.call(200, "PUT", today, obj{"count": 1})
	eve.call(403, "DELETE", group, nil)
	bob.call(200, "DELETE", group, nil)
	if n := length(bob.call(200, "GET", "/habits?archived=1", nil)["list"]); n != 3 {
		t.Errorf("bob has %d archived habits, want 3", n)
	}
}

func TestRejectsCrossOriginAndWrongClock(t *testing.T) {
	s := newServer(t)
	r := httptest.NewRequest("POST", "/api/login", strings.NewReader("{}"))
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Errorf("cross-site request: %d", w.Code)
	}
	r = httptest.NewRequest("GET", "/api/status", nil)
	r.Header.Set("X-Today", day0(3))
	w = httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Errorf("future date: %d", w.Code)
	}
}
