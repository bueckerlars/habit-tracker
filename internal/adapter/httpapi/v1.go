package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

// The public API for other programs, described in docs/API.md. Its format is
// separate from json.go and must stay compatible.

type habitV1 struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Emoji      string `json:"emoji"`
	Unit       string `json:"unit"`
	Target     int    `json:"target"`
	Step       int    `json:"step"`
	Schedule   string `json:"schedule"`
	CountToday int    `json:"count_today"`
	DoneToday  bool   `json:"done_today"`
	DueToday   bool   `json:"due_today"`
	Paused     bool   `json:"paused"`
	Streak     int    `json:"streak"`
	StreakUnit string `json:"streak_unit"`
	WeekDone   int    `json:"week_done"`
}

// withToken lets in only who sends an API token in the Authorization header.
func withToken(logs bool, h handler) handler {
	return func(c *request) (any, error) {
		// First, so that a request that is held open cannot outlive its token.
		body, err := io.ReadAll(c.r.Body)
		if err != nil {
			return nil, domain.ErrInvalid
		}
		c.r.Body = io.NopCloser(bytes.NewReader(body))
		scheme, token, _ := strings.Cut(c.r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			token = ""
		}
		actor, err := c.app.AuthenticateAPIToken(c.r.Context(), strings.TrimSpace(token), logs)
		if errors.Is(err, domain.ErrInvalidToken) {
			c.w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		}
		if err != nil {
			return nil, err
		}
		c.actor = actor
		return h(c)
	}
}

// toHabitV1 needs the owner's date to find the count of today.
func (c *request) toHabitV1(p app.Progress) habitV1 {
	unit := "days"
	if p.Rule.Kind == "weekly" {
		unit = "weeks"
	}
	d := p.Personal()
	return habitV1{
		ID: p.ID, Name: p.Name, Emoji: p.Emoji, Unit: p.Unit, Target: d.Rule.Target, Step: d.Step, Schedule: p.Rule.Kind,
		CountToday: p.Days[c.actor.Today].Count, DoneToday: p.DoneToday, DueToday: p.Due, Paused: p.Paused,
		Streak: p.Current, StreakUnit: unit, WeekDone: p.WeekDone,
	}
}

// decodeV1 refuses unknown fields and anything after the object: a mistake would otherwise log something else than intended.
func decodeV1[T any](c *request) (in T, err error) {
	d := json.NewDecoder(c.r.Body)
	d.DisallowUnknownFields()
	if err = d.Decode(&in); errors.Is(err, io.EOF) { // without a body
		return in, nil
	}
	if err != nil || d.Decode(&struct{}{}) != io.EOF {
		return in, domain.ErrInvalid
	}
	return in, nil
}

func listHabitsV1(c *request) (any, error) {
	habits, err := c.app.Habits(c.r.Context(), c.actor, false)
	return mapAll(habits, c.toHabitV1), err
}

func getHabitV1(c *request) (any, error) {
	p, err := c.app.ActiveHabit(c.r.Context(), c.actor, c.habitID("id"))
	return c.toHabitV1(p), err
}

func logHabitV1(c *request) (any, error) {
	in, err := decodeV1[struct {
		Amount *int
		Day    string
	}](c)
	if err != nil {
		return nil, err
	}
	p, err := c.app.AddToDay(c.r.Context(), c.actor, c.habitID("id"), in.Day, in.Amount)
	return c.toHabitV1(p), err
}

func setDayV1(c *request) (any, error) {
	in, err := decodeV1[struct{ Count *int }](c)
	if err != nil {
		return nil, err
	}
	if in.Count == nil { // not 0, which would delete the entry
		return nil, domain.ErrInvalid
	}
	p, err := c.app.SetDay(c.r.Context(), c.actor, c.habitID("id"), c.r.PathValue("day"), *in.Count, false)
	return c.toHabitV1(p), err
}
