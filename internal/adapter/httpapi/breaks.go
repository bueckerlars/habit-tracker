package httpapi

func listBreaks(c *request) (any, error) {
	breaks, err := c.app.Breaks(c.r.Context(), c.actor)
	return mapAll(breaks, toBreak), err
}

func addBreak(c *request) (any, error) {
	in, err := decode[struct {
		HabitID     string `json:"habit_id"` // empty = all habits
		From, Until string
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.AddBreak(c.r.Context(), c.actor, in.HabitID, in.From, in.Until)
}

func endBreak(c *request) (any, error) {
	return nil, c.app.EndBreak(c.r.Context(), c.actor, c.pathID("id"))
}

func deleteBreak(c *request) (any, error) {
	return nil, c.app.DeleteBreak(c.r.Context(), c.actor, c.pathID("id"))
}
