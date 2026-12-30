package httpapi

import "habit-tracker/internal/domain"

func (c *request) entryID() domain.EntryID {
	return domain.EntryID{HabitID: c.pathID("id"), UserID: c.pathID("user"), Day: c.r.PathValue("day")}
}

func getEntry(c *request) (any, error) {
	e, err := c.app.Entry(c.r.Context(), c.actor, c.entryID())
	return toEntry(e), err
}

func setReaction(c *request) (any, error) {
	in, err := decode[struct {
		Emoji string
		On    bool
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.React(c.r.Context(), c.actor, c.entryID(), in.Emoji, in.On)
}

func addComment(c *request) (any, error) {
	in, err := decode[struct{ Text string }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.Comment(c.r.Context(), c.actor, c.entryID(), in.Text)
}

func deleteComment(c *request) (any, error) {
	return nil, c.app.DeleteComment(c.r.Context(), c.actor, c.entryID(), c.pathID("comment"))
}
