package httpapi

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	"habit-tracker/internal/domain/streak"
)

func picture(t *testing.T, side int) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, side, side)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestProfile(t *testing.T) {
	c := newServer(t)
	lars, _ := c.signup("lars")
	lars.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	c.signup("anna")

	u := lars.call(200, "PUT", "/me/profile", obj{"username": "Lars.B", "description": "  Runs  "})
	if u["username"] != "Lars.B" || u["description"] != "Runs" {
		t.Errorf("got %v", u)
	}
	lars.call(200, "PUT", "/me/profile", obj{"username": "lars.b"}) // only the case changes
	lars.call(409, "PUT", "/me/profile", obj{"username": "ANNA"})
	lars.call(400, "PUT", "/me/profile", obj{"username": ""})
	lars.call(400, "PUT", "/me/profile", obj{"username": "lars", "description": strings.Repeat("x", 201)})
	if u := lars.call(200, "GET", "/status", nil)["user"].(obj); u["username"] != "lars.b" || u["description"] != "" {
		t.Errorf("after refused changes: %v", u)
	}
	c.call(401, "POST", "/login", obj{"username": "lars", "password": "password1"})
	c.call(200, "POST", "/login", obj{"username": "lars.b", "password": "password1"})
}

func TestWelcomeEndsOnAllDevices(t *testing.T) {
	c := newServer(t)
	lars, _ := c.signup("lars")
	c.call(401, "POST", "/me/welcomed", nil)
	if u := lars.call(200, "PUT", "/me/profile", obj{"username": "lars", "description": "Runs"}); u["welcomed"] != false {
		t.Errorf("after the first step: %v", u)
	}
	lars.call(200, "POST", "/me/welcomed", nil)
	if u := c.call(200, "POST", "/login", obj{"username": "lars", "password": "password1"}); u["welcomed"] != true || u["description"] != "Runs" {
		t.Errorf("on another device: %v", u)
	}
}

func TestAvatar(t *testing.T) {
	c := newServer(t)
	admin, _ := c.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	lars, larsID := c.signup("lars")
	anna, _ := c.signup("anna")

	var asPNG bytes.Buffer
	if err := png.Encode(&asPNG, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]byte{
		"nothing": nil, "script": []byte("<script>"), "png": asPNG.Bytes(),
		"too many pixels": picture(t, 513), "too many bytes": append(picture(t, 8), make([]byte, 46<<10)...),
	} {
		if got := lars.call(400, "PUT", "/me/avatar", obj{"image": bad}); got["error"] != "invalid_image" {
			t.Errorf("%s: got %v", name, got)
		}
	}

	first := lars.call(200, "PUT", "/me/avatar", obj{"image": picture(t, 8)})["avatar"].(string)
	want := picture(t, 16)
	address := lars.call(200, "PUT", "/me/avatar", obj{"image": want})["avatar"].(string)
	if address == first {
		t.Error("the address must change with the picture, because browsers keep it")
	}
	get := func(c *client, status int) {
		t.Helper()
		w := c.raw("GET", address, "")
		if w.Code != status {
			t.Fatalf("status %d, want %d", w.Code, status)
		}
		if status == 200 && (!bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Content-Type") != "image/jpeg") {
			t.Errorf("got %d bytes of %s", w.Body.Len(), w.Header().Get("Content-Type"))
		}
	}
	get(lars, 200)
	get(admin, 200)
	get(anna, 404) // a stranger
	get(c, 401)

	group := id(lars.call(200, "POST", "/groups", obj{"name": "Crew"}))
	detail := lars.call(200, "GET", fmt.Sprintf("/groups/%d", group), nil)
	anna.call(200, "POST", "/join/"+detail["join_token"].(string), nil)
	get(anna, 200)
	member := anna.call(200, "GET", fmt.Sprintf("/groups/%d", group), nil)["members"].([]any)[0].(obj)
	if id(member) != larsID || member["avatar"] != address {
		t.Errorf("got member %v", member)
	}

	if u := lars.call(200, "DELETE", "/me/avatar", nil); u["avatar"] != "" {
		t.Errorf("got %v", u)
	}
	get(lars, 404)
}

func TestVersion(t *testing.T) {
	c := newServer(t)
	c.call(401, "GET", "/version", nil) // strangers do not learn which holes the app has
	lars, _ := c.signup("lars")
	if v := lars.call(200, "GET", "/version", nil); v["version"] != "v1.2.3" || v["update"] != "" {
		t.Errorf("got %v", v)
	}
}

func TestPhotoLimits(t *testing.T) {
	c := newServer(t)
	lars, larsID := c.signup("lars")
	h := hid(lars.call(200, "POST", "/habits", running))
	lars.call(200, "PUT", fmt.Sprintf("/habits/%s/days/%s", h, day0(0)), obj{"count": 1})
	entry := fmt.Sprintf("/habits/%s/entries/%d/%s", h, larsID, day0(0))

	// The largest photo passes, although other requests are much more limited.
	largest := append(picture(t, 1600), make([]byte, 1<<20)...)[:1<<20]
	lars.call(200, "PUT", entry+"/photo", obj{"image": largest})
	lars.call(400, "PUT", entry+"/photo", obj{"image": append(largest, 0)})
	lars.call(400, "POST", entry+"/comments", obj{"text": "x", "image": largest})
	c.call(401, "PUT", entry+"/photo", obj{"image": largest})

	address := lars.call(200, "GET", entry, nil)["photo"].(string)
	w := lars.raw("GET", address, "")
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), largest) || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("status %d, %d bytes of %s", w.Code, w.Body.Len(), w.Header().Get("Content-Type"))
	}
	if w := c.raw("GET", address, ""); w.Code != 401 {
		t.Errorf("a stranger got status %d", w.Code)
	}
}

func TestEndDay(t *testing.T) {
	s := newServer(t)
	u, _ := s.signup("admin")
	// At any moment it is between 1:00 and 2:00 in one of these zones.
	offset := (25 - time.Now().UTC().Hour()) % 24
	if offset > 12 {
		offset -= 24
	}
	zone := fmt.Sprintf("Etc/GMT%+d", -offset) // these have the opposite sign
	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	next := time.Now().In(location).Format(streak.DayFormat)
	day := streak.AddDays(next, -1)
	path := "/api/v1/habits/" + hid(u.call(200, "POST", "/habits", running))
	_, header := u.newAPIToken("Test", true)
	send := func(method, path, body, today string) {
		t.Helper()
		if w := u.raw(method, path, body, "X-Today", today, "X-Time-Zone", zone); w.Code != 200 {
			t.Fatalf("%s %s: status %d: %s", method, path, w.Code, w.Body)
		}
	}
	logged := func(want string) {
		t.Helper()
		w := (&client{t: t, h: s.h}).raw("POST", path+"/log", "", header...)
		if w.Code != 200 {
			t.Fatalf("status %d: %s", w.Code, w.Body)
		}
		if w := u.raw("GET", "/api/habits", "", "X-Today", next); !strings.Contains(w.Body.String(), want) {
			t.Errorf("want %s in %s", want, w.Body)
		}
	}
	send("GET", "/api/habits", "", day)
	logged(`"` + day + `":{"count":1,`)
	send("PUT", "/api/me/day", `{"day": "`+day+`"}`, day)
	if user := u.call(200, "GET", "/status", nil)["user"].(obj); user["ended_day"] != day {
		t.Errorf("ended_day %v, want %s", user["ended_day"], day)
	}
	if got := u.call(200, "GET", "/me/day?ended=", nil)["ended_day"]; got != day {
		t.Errorf("a waiting device got %v, want %s", got, day)
	}
	logged(`"` + next + `":{"count":1,`)
	send("DELETE", "/api/me/day", "", next)
	logged(`"` + day + `":{"count":2,`)
	u.call(400, "PUT", "/me/day", obj{"day": next})
	s.call(401, "GET", "/me/day", nil)
}
