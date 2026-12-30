package httpapi

import (
	"fmt"
	"testing"
)

func TestFeedHabitNamesTheGroupWhenItIsUnique(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, bobID := s.signup("bob")

	groupID := id(admin.call(200, "POST", "/groups", obj{"name": "Runners"}))
	group := fmt.Sprintf("/groups/%d", groupID)
	bob.call(200, "POST", fmt.Sprintf("/join/%s", admin.call(200, "GET", group, nil)["join_token"]), nil)

	shared := id(bob.call(200, "POST", "/habits", running))
	bob.call(200, "PUT", fmt.Sprintf("/habits/%d/shares", shared), obj{"group_ids": []int{groupID}})
	together := id(admin.call(200, "POST", group+"/habits", running))
	bob.call(200, "POST", fmt.Sprintf("/habits/%d/membership", together), nil)

	for _, habitID := range []int{shared, together} {
		day := fmt.Sprintf("/habits/%d/days/%s", habitID, day0(0))
		entry := fmt.Sprintf("/habits/%d/entries/%d/%s", habitID, bobID, day0(0))
		bob.call(200, "PUT", day, obj{"count": 1})
		bob.call(200, "PUT", entry+"/photo", obj{"image": picture(t, 10)})
	}

	items := admin.call(200, "GET", "/feed", nil)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("%d feed items", len(items))
	}
	for _, raw := range items {
		habit := raw.(map[string]any)["habit"].(map[string]any)
		if habit["group_id"] != float64(groupID) {
			t.Errorf("habit %v group_id = %v", habit["id"], habit["group_id"])
		}
	}

	other := id(admin.call(200, "POST", "/groups", obj{"name": "Readers"}))
	bob.call(200, "POST", fmt.Sprintf("/join/%s", admin.call(200, "GET", fmt.Sprintf("/groups/%d", other), nil)["join_token"]), nil)
	bob.call(200, "PUT", fmt.Sprintf("/habits/%d/shares", shared), obj{"group_ids": []int{groupID, other}})

	for _, raw := range admin.call(200, "GET", "/feed", nil)["items"].([]any) {
		habit := raw.(map[string]any)["habit"].(map[string]any)
		if int(habit["id"].(float64)) == shared && habit["group_id"] != nil {
			t.Errorf("shared habit in two groups has group_id %v", habit["group_id"])
		}
	}
}
