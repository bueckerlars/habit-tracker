package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// The format of exported files. It is separate from the JSON of the API, because old
// files must stay readable: a change needs a new version and a default for older ones.

const (
	fileFormat  = "habit-tracker"
	fileVersion = 2 // since 0.7: habits to quit, units, higher targets
)

type fileJSON struct {
	Format     string         `json:"format"`
	Version    int            `json:"version"`
	ExportedOn string         `json:"exported_on"`
	Breaks     few[fileRange] `json:"breaks"` // for all habits
	Habits     few[fileHabit] `json:"habits"`
}

type fileHabit struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Emoji       string            `json:"emoji"`
	Color       string            `json:"color"`
	Unit        string            `json:"unit,omitempty"`
	Step        int               `json:"step,omitempty"`
	Amounts     few[int]          `json:"amounts,omitempty"`
	Archived    bool              `json:"archived"`
	Group       string            `json:"group"` // only for information, empty for a personal habit
	JoinedOn    string            `json:"joined_on"`
	Rules       few[fileRule]     `json:"rules"`
	Pauses      few[fileRange]    `json:"pauses"` // while it was archived
	Breaks      few[fileRange]    `json:"breaks"`
	Entries     map[string]int    `json:"entries"`               // count per day
	Notes       map[string]string `json:"notes"`                 // text per day
	Reminder    string            `json:"reminder,omitempty"`    // HH:MM
	TimeOfDay   string            `json:"time_of_day,omitempty"` // morning, midday or evening
	Category    string            `json:"category,omitempty"`
}

type fileRule struct {
	From     string      `json:"from"`
	Kind     string      `json:"kind"`
	Weekdays few[string] `json:"weekdays,omitempty"`
	Times    int         `json:"times,omitempty"` // per week
	Target   int         `json:"target"`
}

// fileRange includes both days.
type fileRange struct {
	From  string `json:"from"`
	Until string `json:"until,omitempty"` // empty = open-ended
}

// few is a list that stops reading a file early. A small file with millions of
// empty items would need gigabytes of memory otherwise.
type few[T any] []T

const maxFew = domain.MaxRules // the highest limit the core has for any of these lists

func (f *few[T]) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	start, err := d.Token()
	if err != nil || start == nil { // null
		return err
	}
	if start != json.Delim('[') {
		return domain.ErrInvalidFile
	}
	for d.More() {
		if len(*f) == maxFew {
			return domain.ErrInvalidFile
		}
		var item T
		if err := d.Decode(&item); err != nil {
			return err
		}
		*f = append(*f, item)
	}
	return nil
}

var weekdayNames = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

func toFileRule(r streak.Rule) fileRule {
	out := fileRule{From: r.From, Kind: r.Kind, Times: r.Times, Target: r.Target}
	for i, name := range weekdayNames {
		if r.Weekdays>>i&1 == 1 {
			out.Weekdays = append(out.Weekdays, name)
		}
	}
	return out
}

// rule turns unknown weekdays into a mask that the core rejects.
func (r fileRule) rule() streak.Rule {
	out := streak.Rule{From: r.From, Kind: r.Kind, Times: r.Times, Target: r.Target}
	for _, name := range r.Weekdays {
		if i := slices.Index(weekdayNames, name); i >= 0 {
			out.Weekdays |= 1 << i
		} else {
			out.Weekdays |= 1 << len(weekdayNames)
		}
	}
	return out
}

func toFileRange(p streak.Pause) fileRange { return fileRange(toRange(p)) }

// pause turns an invalid last day into one in the year 1, which the core rejects.
func (r fileRange) pause() streak.Pause {
	if r.Until == "" {
		return streak.Pause{Start: r.From}
	}
	return streak.Pause{Start: r.From, End: streak.AddDays(r.Until, 1)}
}

func toFileHabit(d app.HabitData) fileHabit {
	out := fileHabit{
		Name: d.Name, Description: d.Description, Emoji: d.Emoji, Color: d.Color, Unit: d.Unit, Step: d.Step, Amounts: d.Amounts, Archived: d.Archived, JoinedOn: d.JoinedOn,
		Rules: mapAll(d.Rules, toFileRule), Pauses: mapAll(d.Pauses, toFileRange), Breaks: mapAll(d.Breaks, toFileRange),
		Entries: d.Entries, Notes: d.Notes, Reminder: d.Reminder, TimeOfDay: d.Place.TimeOfDay, Category: d.Place.Category,
	}
	if d.Group != nil {
		out.Group = d.Group.Name
	}
	return out
}

func (h fileHabit) data() app.HabitData {
	return app.HabitData{
		Habit:    domain.Habit{Details: domain.Details{Name: h.Name, Description: h.Description, Emoji: h.Emoji, Color: h.Color, Unit: h.Unit, Step: h.Step, Amounts: h.Amounts}, Archived: h.Archived},
		JoinedOn: h.JoinedOn,
		Rules:    mapAll(h.Rules, fileRule.rule),
		Pauses:   mapAll(h.Pauses, fileRange.pause),
		Breaks:   mapAll(h.Breaks, fileRange.pause),
		Entries:  h.Entries,
		Notes:    h.Notes,
		Reminder: h.Reminder,
		Place:    domain.Place{TimeOfDay: h.TimeOfDay, Category: h.Category},
	}
}

// download is sent as a file instead of as JSON.
type download struct {
	name, contentType string
	write             func(w io.Writer) error
}

func (d download) send(w http.ResponseWriter) error {
	h := w.Header()
	h.Set("Content-Type", d.contentType)
	h.Set("Content-Disposition", `attachment; filename="`+d.name+`"`)
	h.Set("Cache-Control", "no-store")
	return d.write(w)
}

func (c *request) download(suffix, contentType string, write func(io.Writer) error) download {
	return download{"habit-tracker-" + c.actor.Today + suffix, contentType, write}
}

// exportAs prepares the whole file, so that a slow client does not keep others waiting for their turn.
func (c *request) exportAs(suffix, contentType string, write func(io.Writer, app.Data) error) (any, error) {
	c.extendDeadline()
	var file bytes.Buffer
	err := c.app.Transfer(c.r.Context(), func() error {
		data, err := c.app.Export(c.r.Context(), c.actor)
		if err != nil {
			return err
		}
		return write(&file, data)
	})
	return c.download(suffix, contentType, func(w io.Writer) error {
		_, err := file.WriteTo(w)
		return err
	}), err
}

func exportJSON(c *request) (any, error) {
	return c.exportAs(".json", "application/json", func(w io.Writer, data app.Data) error {
		e := json.NewEncoder(w)
		e.SetEscapeHTML(false)
		return e.Encode(fileJSON{
			Format: fileFormat, Version: fileVersion, ExportedOn: c.actor.Today,
			Breaks: mapAll(data.Breaks, toFileRange), Habits: mapAll(data.Habits, toFileHabit),
		})
	})
}

func exportCSV(c *request) (any, error) {
	return c.exportAs(".csv", "text/csv; charset=utf-8", func(w io.Writer, data app.Data) error { return writeCSV(w, data.Habits) })
}

// writeCSV writes a line for each day with an entry or a note.
func writeCSV(w io.Writer, habits []app.HabitData) error {
	if _, err := io.WriteString(w, "\ufeff"); err != nil { // Excel needs it to recognize UTF-8
		return err
	}
	out := csv.NewWriter(w)
	_ = out.Write([]string{"day", "habit", "count", "target", "completed", "note", "unit"}) // Error reports a failure
	for _, h := range habits {
		days := slices.AppendSeq(slices.Collect(maps.Keys(h.Entries)), maps.Keys(h.Notes))
		slices.Sort(days)
		for _, day := range slices.Compact(days) {
			rule := streak.RuleOn(h.Rules, day)
			count, target, completed := h.Entries[day], rule.Target, "no"
			if rule.Quit() && count == 0 {
				completed = "" // only a note
			} else if !rule.Quit() && count >= target {
				completed = "yes"
			}
			_ = out.Write([]string{day, plainCell(h.Name), strconv.Itoa(count), strconv.Itoa(target), completed, plainCell(h.Notes[day]), plainCell(h.Unit)})
		}
	}
	out.Flush()
	return out.Error()
}

// plainCell keeps spreadsheets from running a text as a formula. Some split
// cells at a semicolon or a tab as well, so what follows those counts as a start.
func plainCell(text string) string {
	var out strings.Builder
	start := true
	for _, r := range text {
		if start && strings.ContainsRune("=+-@\t\r", r) {
			out.WriteByte('\'')
		}
		out.WriteRune(r)
		start = strings.ContainsRune(";,\t\r\n", r)
	}
	return out.String()
}

func exportPhotos(c *request) (any, error) {
	c.extendDeadline()
	photos, err := c.app.OwnPhotos(c.r.Context(), c.actor)
	return c.download("-photos.zip", "application/zip", func(w io.Writer) error {
		archive, used := zip.NewWriter(w), map[string]bool{}
		for _, p := range photos {
			c.extendDeadline() // thousands of photos take longer than any fixed time
			image, err := c.app.Photo(c.r.Context(), c.actor, p.Entry)
			if errors.Is(err, domain.ErrNotFound) {
				continue // removed during the download
			} else if err != nil {
				return err
			}
			day, _ := time.Parse(streak.DayFormat, p.Entry.Day)
			file, err := archive.CreateHeader(&zip.FileHeader{Name: photoName(used, p), Method: zip.Store, Modified: day}) // JPEG is compressed already
			if err != nil {
				return err
			}
			if _, err := file.Write(image); err != nil {
				return err
			}
		}
		return archive.Close()
	}), err
}

// photoName returns a file name such as 2026-12-30-running.jpg that works everywhere and is not used yet.
func photoName(used map[string]bool, p app.OwnPhoto) string {
	words := strings.FieldsFunc(strings.ToLower(p.HabitName), func(r rune) bool { return !unicode.In(r, unicode.L, unicode.M, unicode.N) })
	name := []rune(strings.Join(append([]string{p.Entry.Day}, words...), "-"))
	base := string(name[:min(len(name), 50)]) // file systems allow 255 bytes
	unique := base
	for n := 2; used[unique]; n++ {
		unique = fmt.Sprintf("%s-%d", base, n)
	}
	used[unique] = true
	return unique + ".jpg"
}

// maxImportBody fits 200 habits logged on every day since domain.FirstDay.
const maxImportBody = 32 << 20

// importFile takes an exported file that the browser reduced to the chosen habits.
func importFile(c *request) (any, error) {
	c.extendDeadline()
	body, err := io.ReadAll(c.r.Body) // before it is our turn, because uploads can be slow
	if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
		return nil, domain.ErrFileTooLarge
	} else if err != nil {
		return nil, domain.ErrInvalidFile
	}
	return nil, c.app.Transfer(c.r.Context(), func() error { return c.importData(body) })
}

func (c *request) importData(body []byte) error {
	var in fileJSON
	if json.Unmarshal(body, &in) != nil {
		return domain.ErrInvalidFile
	}
	if in.Format != fileFormat || in.Version < 1 {
		return domain.ErrInvalidFile
	}
	if in.Version > fileVersion {
		return domain.ErrNewerFile
	}
	return c.app.Import(c.r.Context(), c.actor, app.Data{Breaks: mapAll(in.Breaks, fileRange.pause), Habits: mapAll(in.Habits, fileHabit.data)})
}
