package httpapi

import "habit-tracker/internal/domain"

func listHabits(c *request) (any, error) {
	habits, err := c.app.Habits(c.r.Context(), c.actor, c.r.URL.Query().Get("archived") == "1")
	return mapAll(habits, toProgress), err
}

func getHabit(c *request) (any, error) {
	p, err := c.app.Habit(c.r.Context(), c.actor, c.habitID("id"))
	return toProgress(p), err
}

func getReview(c *request) (any, error) {
	r, err := c.app.Review(c.r.Context(), c.actor, int(c.pathID("year")))
	return toReview(r), err
}

func createHabit(c *request) (any, error) {
	in, err := decode[detailsJSON](c)
	if err != nil {
		return nil, err
	}
	p, err := c.app.CreateHabit(c.r.Context(), c.actor, in.details())
	return toProgress(p), err
}

func updateHabit(c *request) (any, error) {
	in, err := decode[detailsJSON](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.UpdateHabit(c.r.Context(), c.actor, c.habitID("id"), in.details())
}

func deleteHabit(c *request) (any, error) {
	return nil, c.app.DeleteHabit(c.r.Context(), c.actor, c.habitID("id"))
}

func archiveHabit(c *request) (any, error) {
	return nil, c.app.ArchiveHabit(c.r.Context(), c.actor, c.habitID("id"))
}

func restoreHabit(c *request) (any, error) {
	return nil, c.app.RestoreHabit(c.r.Context(), c.actor, c.habitID("id"))
}

func joinHabit(c *request) (any, error) {
	in, err := decodeJoin(c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.JoinHabit(c.r.Context(), c.actor, c.habitID("id"), in.Target, in.Unit)
}

func rejoinHabit(c *request) (any, error) {
	in, err := decodeJoin(c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.RejoinHabit(c.r.Context(), c.actor, c.habitID("id"), c.habitID("previous"), in.Target, in.Unit)
}

type joinJSON struct {
	Target int    // my own, or 0
	Unit   string // of the target
}

// decodeJoin allows a request without a body, which joins with the target of the group.
func decodeJoin(c *request) (joinJSON, error) { return decodeV1[joinJSON](c) }

func setOwn(c *request) (any, error) {
	in, err := decode[struct {
		valuesJSON
		Unit string `json:"unit"`
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetOwn(c.r.Context(), c.actor, c.habitID("id"), in.Target, in.Step, in.Amounts, in.Unit)
}

func leaveHabit(c *request) (any, error) {
	return nil, c.app.LeaveHabit(c.r.Context(), c.actor, c.habitID("id"))
}

func setDay(c *request) (any, error) {
	in, err := decode[struct {
		Count   int
		Discard bool
		Ago     float64 // seconds since the change was made, if it could not be sent then
	}](c)
	if err != nil {
		return nil, err
	}
	p, err := c.app.SetDayLate(c.r.Context(), c.actor, c.habitID("id"), c.r.PathValue("day"), in.Count, in.Discard, in.Ago)
	return toProgress(p), err
}

func setNote(c *request) (any, error) {
	in, err := decode[struct{ Text string }](c)
	if err != nil {
		return nil, err
	}
	p, err := c.app.SetNote(c.r.Context(), c.actor, c.habitID("id"), c.r.PathValue("day"), in.Text)
	return toProgress(p), err
}

func orderHabits(c *request) (any, error) {
	in, err := decode[struct{ IDs []string }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.ReorderHabits(c.r.Context(), c.actor, in.IDs)
}

func setPlace(c *request) (any, error) {
	in, err := decode[placeJSON](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetPlace(c.r.Context(), c.actor, c.habitID("id"), domain.Place(in))
}

func setShares(c *request) (any, error) {
	in, err := decode[struct {
		GroupIDs []int64 `json:"group_ids"`
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.ShareHabit(c.r.Context(), c.actor, c.habitID("id"), in.GroupIDs)
}
