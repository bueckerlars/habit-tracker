package httpapi

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (c *client) raw(method, path, body string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	return w
}

func TestRejectsBrokenRequests(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	for name, tt := range map[string]struct {
		method, path, body string
		status             int
	}{
		"no JSON":         {"POST", "/api/habits", "{", 400},
		"empty body":      {"POST", "/api/habits", "", 400},
		"wrong type":      {"POST", "/api/groups", `{"name": 5}`, 400},
		"count overflow":  {"PUT", "/api/habits/1/days/" + day0(0), `{"count": 1e30}`, 400},
		"body too large":  {"POST", "/api/groups", `{"name": "` + strings.Repeat("x", 70_000) + `"}`, 400},
		"id is no number": {"GET", "/api/habits/abc", "", 404},
		"id overflow":     {"GET", "/api/habits/99999999999999999999", "", 404},
		"unknown route":   {"GET", "/api/nope", "", 404},
	} {
		t.Run(name, func(t *testing.T) {
			w := u.raw(tt.method, tt.path, tt.body)
			if w.Code != tt.status || !strings.Contains(w.Body.String(), `"error"`) {
				t.Errorf("status %d, want %d: %s", w.Code, tt.status, w.Body)
			}
		})
	}
}

func TestDeviceDate(t *testing.T) {
	s := newServer(t)
	now := time.Now().UTC()
	for offset, want := range map[time.Duration]int{
		14 * time.Hour:  200, // Kiritimati
		-12 * time.Hour: 200, // Baker Island
		40 * time.Hour:  400,
		-40 * time.Hour: 400,
	} {
		if w := s.raw("GET", "/api/status", "", "X-Today", now.Add(offset).Format("2006-01-02")); w.Code != want {
			t.Errorf("offset %v: status %d, want %d", offset, w.Code, want)
		}
	}
	if w := s.raw("GET", "/api/status", "", "X-Today", "today"); w.Code != 400 {
		t.Errorf("no date: status %d", w.Code)
	}
}

func TestSessionCookie(t *testing.T) {
	for _, tt := range []struct {
		mode  SecureCookie
		proto string
		want  bool
	}{
		{SecureAuto, "http", false},
		{SecureAuto, "https", true},
		{SecureAlways, "http", true},
		{SecureNever, "https", false},
	} {
		s := newServerWith(t, Config{SessionLifetime: 2 * time.Hour, SecureCookie: tt.mode}, nil)
		w := s.raw("POST", "/api/register", `{"username": "admin", "password": "password1"}`, "X-Forwarded-Proto", tt.proto)
		if c := w.Result().Cookies(); len(c) != 1 || c[0].Secure != tt.want || c[0].MaxAge != 7200 || !c[0].HttpOnly {
			t.Errorf("%s over %s: cookies %v", tt.mode, tt.proto, c)
		}
	}
}

func TestSessionTokens(t *testing.T) {
	u, userID := newServer(t).signup("admin")
	withoutID, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{1, jwt.RegisteredClaims{
		Subject: fmt.Sprint(userID), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}).SignedString([]byte("test secret"))
	if err != nil {
		t.Fatal(err)
	}
	sign := func(secret string, method jwt.SigningMethod, expires *jwt.NumericDate) string {
		token, err := jwt.NewWithClaims(method, claims{1, jwt.RegisteredClaims{ID: "test", Subject: fmt.Sprint(userID), ExpiresAt: expires}}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	future, past := jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.NewNumericDate(time.Now().Add(-time.Hour))
	for name, tt := range map[string]struct {
		token  string
		status int
	}{
		"valid":           {sign("test secret", jwt.SigningMethodHS256, future), 200},
		"expired":         {sign("test secret", jwt.SigningMethodHS256, past), 401},
		"never expires":   {sign("test secret", jwt.SigningMethodHS256, nil), 401},
		"wrong secret":    {sign("guess", jwt.SigningMethodHS256, future), 401},
		"other algorithm": {sign("test secret", jwt.SigningMethodHS512, future), 401},
		"garbage":         {"x.y.z", 401},
		"cannot log out":  {withoutID, 401},
	} {
		t.Run(name, func(t *testing.T) {
			c := &client{t: t, h: u.h, cookie: &http.Cookie{Name: cookieName, Value: tt.token}}
			c.call(tt.status, "GET", "/habits", nil)
		})
	}
}

// Whoever wins the race for the first account, there must be exactly one admin.
func TestConcurrentFirstRegistration(t *testing.T) {
	s := newServer(t)
	codes := make([]int, 8)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() {
			codes[i] = s.raw("POST", "/api/register", fmt.Sprintf(`{"username": "user%d", "password": "password1"}`, i)).Code
		})
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		switch code {
		case 200:
			created++
		case 403:
		default:
			t.Errorf("status %d", code)
		}
	}
	if created != 1 {
		t.Errorf("%d accounts created while registration was closed", created)
	}
}

func TestOneInviteForManyVisitors(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "invite"})
	token := admin.call(200, "POST", "/admin/invites", nil)["token"]
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			s.raw("POST", "/api/register", fmt.Sprintf(`{"username": "user%d", "password": "password1", "invite": %q}`, i, token))
		})
	}
	wg.Wait()
	if n := length(admin.call(200, "GET", "/admin", nil)["users"]); n != 2 {
		t.Errorf("%d users, want 2", n)
	}
}

func TestLogoutEndsOnlyThisSession(t *testing.T) {
	phone, _ := newServer(t).signup("admin")
	laptop := &client{t: t, h: phone.h}
	laptop.call(200, "POST", "/login", obj{"username": "admin", "password": "password1"})
	copied := &client{t: t, h: phone.h, cookie: phone.cookie}
	phone.call(200, "POST", "/logout", nil)
	copied.call(401, "GET", "/habits", nil)
	laptop.call(200, "GET", "/habits", nil)
	(&client{t: t, h: phone.h}).call(200, "POST", "/logout", nil) // not signed in
}

func TestLargeAnswersAreCompressed(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	small := u.raw("GET", "/api/habits", "", "Accept-Encoding", "gzip")
	if small.Header().Get("Content-Encoding") != "" {
		t.Error("a small answer was compressed")
	}
	for range 10 {
		u.call(200, "POST", "/habits", running)
	}
	plain := u.raw("GET", "/api/habits", "")
	zipped := u.raw("GET", "/api/habits", "", "Accept-Encoding", "gzip")
	if plain.Header().Get("Content-Encoding") != "" || zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("encodings %q and %q", plain.Header(), zipped.Header())
	}
	z, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body, err := io.ReadAll(z); err != nil || !bytes.Equal(body, plain.Body.Bytes()) {
		t.Errorf("error %v, body %s", err, body)
	}
}
