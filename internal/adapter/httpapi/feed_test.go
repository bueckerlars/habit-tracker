package httpapi

import (
	"fmt"
	"testing"
)

func TestFeedLeadsToTheHabitOfItsAuthor(t *testing.T) {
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

	for _, habitID := range []string{shared, together} {
		day := fmt.Sprintf("/habits/%s/days/%s", habitID, day0(0))
		entry := fmt.Sprintf("/habits/%s/entries/%d/%s", habitID, bobID, day0(0))
		bob.call(200, "PUT", day, obj{"count": 1})
		bob.call(200, "PUT", entry+"/photo", obj{"image": picture(t, 10)})
	}

	check := func() {
		t.Helper()
		items := admin.call(200, "GET", "/feed", nil)["items"].([]any)
		if len(items) != 2 {
			t.Fatalf("%d feed items", len(items))
		}
		for _, raw := range items {
			habit := raw.(map[string]any)["habit"].(map[string]any)
			admin.call(200, "GET", fmt.Sprintf("/groups/%v/habits/%v/%d", habit["group_id"], habit["id"], bobID), nil)
		}
	}
	check()

	other := id(admin.call(200, "POST", "/groups", obj{"name": "Readers"}))
	bob.call(200, "POST", fmt.Sprintf("/join/%s", admin.call(200, "GET", fmt.Sprintf("/groups/%d", other), nil)["join_token"]), nil)
	bob.call(200, "PUT", fmt.Sprintf("/habits/%s/shares", shared), obj{"group_ids": []int{groupID, other}})
	check() // through either of the two groups
}
