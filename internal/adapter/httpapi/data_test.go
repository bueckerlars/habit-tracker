package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func (c *client) export(kind string) []byte {
	c.t.Helper()
	w := c.raw("GET", "/api/me/export/"+kind, "")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Disposition"), `attachment; filename="habit-tracker-`) {
		c.t.Fatalf("status %d, header %v", w.Code, w.Header())
	}
	return w.Body.Bytes()
}

func testPhoto(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestExportHoldsOnlyOwnData(t *testing.T) {
	s := newServer(t)
	anna, annaID := s.signup("anna")
	anna.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, _ := s.signup("bob")
	group := fmt.Sprintf("/groups/%d", id(anna.call(200, "POST", "/groups", obj{"name": "Runners"})))
	bob.call(200, "POST", "/join/"+anna.call(200, "GET", group, nil)["join_token"].(string), nil)
	habit := fmt.Sprintf("/habits/%s", hid(anna.call(200, "POST", group+"/habits", running)))
	bob.call(200, "POST", habit+"/membership", nil)
	entry := fmt.Sprintf("%s/entries/%d/%s", habit, annaID, day0(0))

	anna.call(200, "PUT", habit+"/days/"+day0(0), obj{"count": 1})
	anna.call(200, "PUT", habit+"/days/"+day0(0)+"/note", obj{"text": "mine & only"})
	anna.call(200, "PUT", entry+"/photo", obj{"image": testPhoto(t)})
	anna.call(200, "PUT", habit+"/reminder", obj{"time": "20:15"})
	bob.call(200, "PUT", habit+"/reminder", obj{"time": "07:30"})
	anna.call(200, "PUT", habit+"/place", obj{"time_of_day": "evening", "category": "Outside"})
	bob.call(200, "PUT", habit+"/place", obj{"time_of_day": "midday", "category": "Duty"})
	bob.call(200, "PUT", habit+"/days/"+day0(0), obj{"count": 77})
	bob.call(200, "PUT", habit+"/days/"+day0(0)+"/note", obj{"text": "bobs secret"})
	bob.call(200, "POST", entry+"/comments", obj{"text": "bobs comment"})
	bob.call(200, "PUT", entry+"/reactions", obj{"emoji": "🔥", "on": true})

	file := string(anna.export("json"))
	for _, want := range []string{`"format":"habit-tracker","version":2`, `"group":"Runners"`, `"` + day0(0) + `":1`, "mine & only", `"reminder":"20:15","time_of_day":"evening","category":"Outside"`} {
		if !strings.Contains(file, want) {
			t.Errorf("%s is missing in %s", want, file)
		}
	}
	texts := file + string(anna.export("csv"))
	for _, secret := range []string{"77", "bob", "🔥", "07:30", "midday", "Duty"} {
		if strings.Contains(texts, secret) {
			t.Errorf("%q is in the export", secret)
		}
	}
	photos := bob.export("photos")
	if z, err := zip.NewReader(bytes.NewReader(photos), int64(len(photos))); err != nil || len(z.File) != 0 {
		t.Errorf("bob has no photos: %v", err)
	}
	for _, kind := range []string{"json", "csv", "photos"} {
		if w := s.raw("GET", "/api/me/export/"+kind, ""); w.Code != 401 {
			t.Errorf("%s without a session: %d", kind, w.Code)
		}
	}
}

func TestCSVIsSafeForSpreadsheets(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	path := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", obj{"name": "=1+1;=2", "unit": "=ml", "emoji": "🏃", "color": "green", "rule": obj{"kind": "daily", "target": 2}})))
	u.call(200, "PUT", path+"/days/"+day0(-1), obj{"count": 2})
	u.call(200, "PUT", path+"/days/"+day0(0), obj{"count": 1})
	u.call(200, "PUT", path+"/days/"+day0(0)+"/note", obj{"text": "@SUM(A1), \"ü\"\nsecond line"})
	u.call(200, "PUT", path+"/days/"+day0(-2)+"/note", obj{"text": "-1"})

	quit := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", obj{"name": "Smoking", "emoji": "🚭", "color": "teal", "rule": obj{"kind": "quit", "target": 1}})))
	u.call(200, "PUT", quit+"/days/"+day0(-1), obj{"count": 1})
	u.call(200, "PUT", quit+"/days/"+day0(-2)+"/note", obj{"text": "easy"})

	data := u.export("csv")
	text, ok := strings.CutPrefix(string(data), "\ufeff")
	if !ok {
		t.Error("no byte order mark")
	}
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"day", "habit", "count", "target", "completed", "note", "unit"},
		{day0(-2), "'=1+1;'=2", "0", "2", "no", "'-1", "'=ml"},
		{day0(-1), "'=1+1;'=2", "2", "2", "yes", "", "'=ml"},
		{day0(0), "'=1+1;'=2", "1", "2", "no", "'@SUM(A1), \"ü\"\nsecond line", "'=ml"},
		{day0(-2), "Smoking", "0", "1", "", "easy", ""},
		{day0(-1), "Smoking", "1", "1", "no", "", ""},
	}
	if !slices.EqualFunc(rows, want, slices.Equal[[]string]) {
		t.Errorf("rows %q", rows)
	}
}

// The download of many photos takes longer than the server allows for a request.
func TestPhotosDownload(t *testing.T) {
	u, userID := newServer(t).signup("admin")
	photo := append(testPhoto(t), make([]byte, 10_000)...) // more than one buffer, so that it is written in several steps
	for _, name := range []string{"Früh / raus!", "früh raus", "../../etc", "🏃"} {
		habit := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", obj{"name": name, "emoji": "🏃", "color": "green", "rule": running["rule"]})))
		u.call(200, "PUT", habit+"/days/"+day0(0), obj{"count": 1})
		u.call(200, "PUT", fmt.Sprintf("%s/entries/%d/%s/photo", habit, userID, day0(0)), obj{"image": photo})
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.h.ServeHTTP(slowWriter{w}, r)
	}))
	server.Config.ReadTimeout, server.Config.WriteTimeout = 50*time.Millisecond, 50*time.Millisecond
	server.Start()
	defer server.Close()
	r, _ := http.NewRequest("GET", server.URL+"/api/me/export/photos", nil)
	r.AddCookie(u.cookie)
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range z.File {
		names = append(names, strings.TrimPrefix(f.Name, day0(0)))
		content, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(content); err != nil || !bytes.Equal(got, photo) || f.Method != zip.Store {
			t.Errorf("%s differs: %v", f.Name, err)
		}
	}
	if want := []string{"-früh-raus.jpg", "-früh-raus-2.jpg", "-etc.jpg", ".jpg"}; !slices.Equal(names, want) {
		t.Errorf("names %q, want %q", names, want)
	}
}

type slowWriter struct{ http.ResponseWriter }

func (w slowWriter) Write(b []byte) (int, error) {
	time.Sleep(100 * time.Millisecond)
	return w.ResponseWriter.Write(b)
}

func (w slowWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func TestImport(t *testing.T) {
	u, _ := newServer(t).signup("admin")
	path := fmt.Sprintf("/habits/%s", hid(u.call(200, "POST", "/habits", obj{"name": "Gym", "emoji": "🏋️", "color": "red", "rule": obj{"kind": "weekdays", "weekdays": 21, "target": 1}})))
	u.call(200, "PUT", path+"/days/"+day0(-3), obj{"count": 5})
	u.call(200, "PUT", path+"/reminder", obj{"time": "20:15"})
	u.call(200, "PUT", path+"/days/"+day0(-3)+"/note", obj{"text": "a \u0000 b 😴"})
	u.call(200, "POST", "/breaks", obj{"habit_id": "", "from": day0(1), "until": day0(3)})
	file := u.export("json")
	var parsed obj
	if err := json.Unmarshal(file, &parsed); err != nil {
		t.Fatal(err)
	}
	u.call(200, "POST", "/me/import", parsed)
	if err := json.Unmarshal(u.export("json"), &parsed); err != nil {
		t.Fatal(err)
	}
	habits := parsed["habits"].([]any)
	if len(habits) != 2 || fmt.Sprint(habits[0]) != fmt.Sprint(habits[1]) || length(parsed["breaks"]) != 1 {
		t.Errorf("after the import: %v", parsed)
	}

	habit := `{"name": "Run", "emoji": "🏃", "color": "green", "rules": [{"kind": "daily", "target": 1}]}`
	head := `{"format": "habit-tracker", "version": 1, `
	for name, tt := range map[string]struct{ body, code string }{
		"no JSON":             {"PNG", "invalid_file"},
		"another file":        {`{"habits": [` + habit + `]}`, "invalid_file"},
		"no version":          {`{"format": "habit-tracker", "habits": [` + habit + `]}`, "invalid_file"},
		"newer version":       {`{"format": "habit-tracker", "version": 3, "habits": [` + habit + `]}`, "newer_file"},
		"cut off":             {head + `"habits": [` + habit, "invalid_file"},
		"no habits":           {head + `"habits": null}`, "invalid_file"},
		"habits are a number": {head + `"habits": 5}`, "invalid_file"},
		"empty habit":         {head + `"habits": [null]}`, "invalid_file"},
		"endless list":        {head + `"habits": [` + strings.Repeat("{},", 1_000_000) + `{}]}`, "invalid_file"},
		"unknown weekday":     {head + `"habits": [` + strings.Replace(habit, `"daily"`, `"weekdays", "weekdays": ["mon", "someday"]`, 1) + `]}`, "invalid_file"},
		"bad end of a break":  {head + `"breaks": [{"from": "2026-01-01", "until": "soon"}], "habits": [` + habit + `]}`, "invalid_file"},
		"bad end of a pause":  {head + `"habits": [` + strings.Replace(habit, `{`, `{"pauses": [{"from": "2026-01-01", "until": "soon"}], `, 1) + `]}`, "invalid_file"},
		"too large":           {head + `"x": "` + strings.Repeat("x", maxImportBody) + `"}`, "file_too_large"},
	} {
		t.Run(name, func(t *testing.T) {
			if w := u.raw("POST", "/api/me/import", tt.body); w.Code != 400 || !strings.Contains(w.Body.String(), `"`+tt.code+`"`) {
				t.Errorf("status %d: %s", w.Code, w.Body)
			}
		})
	}
	u.call(200, "POST", "/me/import", json.RawMessage(head+`"habits": [`+habit+`]}`)) // the rest is optional
}
