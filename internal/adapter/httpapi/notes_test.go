package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Nobody but the author gets a note, not even an admin who owns the group.
func TestNotesArePrivate(t *testing.T) {
	const secret = "my secret note"
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, bobID := s.signup("bob")
	groupID := id(admin.call(200, "POST", "/groups", obj{"name": "Runners"}))
	group := fmt.Sprintf("/groups/%d", groupID)
	bob.call(200, "POST", fmt.Sprintf("/join/%s", admin.call(200, "GET", group, nil)["join_token"]), nil)

	shared := hid(bob.call(200, "POST", "/habits", running))
	bob.call(200, "PUT", fmt.Sprintf("/habits/%s/shares", shared), obj{"group_ids": []int{groupID}})
	together := hid(admin.call(200, "POST", group+"/habits", running))
	bob.call(200, "POST", fmt.Sprintf("/habits/%s/membership", together), nil)

	hidden := func(path string) {
		t.Helper()
		answer, _ := json.Marshal(admin.call(200, "GET", path, nil))
		if text := string(answer); strings.Contains(text, secret) || strings.Contains(text, `"notes"`) {
			t.Errorf("GET %s contains the note: %s", path, text)
		}
	}
	for _, h := range []string{shared, together} {
		day := fmt.Sprintf("/habits/%s/days/%s", h, day0(0))
		entry := fmt.Sprintf("/habits/%s/entries/%d/%s", h, bobID, day0(0))
		bob.call(200, "PUT", day, obj{"count": 1})
		bob.call(200, "PUT", entry+"/photo", obj{"image": picture(t, 10)}) // for the feed
		if got := bob.call(200, "PUT", day+"/note", obj{"text": secret})["notes"].(obj)[day0(0)]; got != secret {
			t.Errorf("bob's own note is %v", got)
		}
		hidden(entry)
		hidden(fmt.Sprintf("%s/habits/%s/%d", group, h, bobID))
	}
	if n := length(admin.call(200, "GET", "/feed", nil)["items"]); n != 2 {
		t.Errorf("%d feed items", n)
	}
	hidden("/feed")
	hidden(group)
	hidden("/habits")
	hidden(fmt.Sprintf("/habits/%s", together)) // the group's owner participates too
	admin.call(404, "GET", fmt.Sprintf("/habits/%s", shared), nil)
	admin.call(404, "PUT", fmt.Sprintf("/habits/%s/days/%s/note", shared, day0(0)), obj{"text": ""})
}
