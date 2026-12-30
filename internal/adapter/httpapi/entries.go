package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"habit-tracker/internal/domain"
)

func (c *request) entryID() domain.EntryID {
	return domain.EntryID{HabitID: c.pathID("id"), UserID: c.pathID("user"), Day: c.r.PathValue("day")}
}

func getEntry(c *request) (any, error) {
	e, err := c.app.Entry(c.r.Context(), c.actor, c.entryID())
	return toFeedItem(e), err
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
	in, err := decode[struct {
		Text    string
		ReplyTo int64 `json:"reply_to"` // id of a comment, or 0
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.Comment(c.r.Context(), c.actor, c.entryID(), in.Text, in.ReplyTo)
}

func likeComment(c *request) (any, error) {
	in, err := decode[struct{ On bool }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.LikeComment(c.r.Context(), c.actor, c.entryID(), c.pathID("comment"), in.On)
}

func deleteComment(c *request) (any, error) {
	return nil, c.app.DeleteComment(c.r.Context(), c.actor, c.entryID(), c.pathID("comment"))
}

// maxPhotoBody fits the largest photo as base64 in JSON.
const maxPhotoBody = domain.MaxPhotoBytes*4/3 + 1<<10

// photoURL changes with the photo, so browsers can keep each one forever.
func photoURL(p domain.Photo) string {
	if p.Version == "" {
		return ""
	}
	return fmt.Sprintf("/api/habits/%d/entries/%d/%s/photo?v=%s", p.Entry.HabitID, p.Entry.UserID, p.Entry.Day, p.Version)
}

func getPhoto(c *request) (any, error) {
	image, err := c.app.Photo(c.r.Context(), c.actor, c.entryID())
	return jpegImage(image), err
}

func setPhoto(c *request) (any, error) {
	// Slow phones need longer than the server allows for other requests. Not every writer supports this.
	control, deadline := http.NewResponseController(c.w), time.Now().Add(5*time.Minute)
	_ = control.SetReadDeadline(deadline)
	_ = control.SetWriteDeadline(deadline)
	in, err := decode[struct {
		Image   []byte // base64 in JSON
		Replace bool
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetPhoto(c.r.Context(), c.actor, c.entryID(), in.Image, in.Replace)
}

func removePhoto(c *request) (any, error) {
	return nil, c.app.RemovePhoto(c.r.Context(), c.actor, c.entryID())
}

func getFeed(c *request) (any, error) {
	before, _ := strconv.ParseInt(c.r.URL.Query().Get("before"), 10, 64) // 0 starts at the newest
	items, more, err := c.app.Feed(c.r.Context(), c.actor, before)
	return feedJSON{mapAll(items, toFeedItem), more}, err
}

func hasNews(c *request) (any, error) {
	unseen, err := c.app.HasNews(c.r.Context(), c.actor)
	return map[string]bool{"unseen": unseen}, err
}

func readNews(c *request) (any, error) {
	news, err := c.app.ReadNews(c.r.Context(), c.actor)
	return mapAll(news, toNews), err
}
