package httpapi

import (
	"fmt"

	"habit-tracker/internal/domain"
)

// jpegImage is sent as it is instead of as JSON.
type jpegImage []byte

// avatarURL changes with the picture, so browsers can keep each one forever.
func avatarURL(userID int64, avatar string) string {
	if avatar == "" {
		return ""
	}
	return fmt.Sprintf("/api/users/%d/avatar?v=%s", userID, avatar)
}

func changedUser(u domain.User, err error) (any, error) { return toUser(u), err }

func updateProfile(c *request) (any, error) {
	in, err := decode[struct{ Username, Description string }](c)
	if err != nil {
		return nil, err
	}
	return changedUser(c.app.UpdateProfile(c.r.Context(), c.actor, in.Username, in.Description))
}

func finishWelcome(c *request) (any, error) {
	return changedUser(c.app.FinishWelcome(c.r.Context(), c.actor))
}

func setNudges(c *request) (any, error) {
	in, err := decode[struct{ Off bool }](c)
	if err != nil {
		return nil, err
	}
	return changedUser(c.app.SetNudges(c.r.Context(), c.actor, in.Off))
}

// waitForDay answers when another device has ended or reopened a day, see web/src/lib/day.ts.
func waitForDay(c *request) (any, error) {
	day, err := c.app.WaitForDay(c.r.Context(), c.actor, c.r.URL.Query().Get("ended"))
	return map[string]string{"ended_day": day}, err
}

func endDay(c *request) (any, error) {
	in, err := decode[struct{ Day string }](c)
	if err != nil {
		return nil, err
	}
	return changedUser(c.app.EndDay(c.r.Context(), c.actor, in.Day))
}

func reopenDay(c *request) (any, error) {
	return changedUser(c.app.ReopenDay(c.r.Context(), c.actor))
}

func setAvatar(c *request) (any, error) {
	in, err := decode[struct{ Image []byte }](c) // base64 in JSON
	if err != nil {
		return nil, err
	}
	return changedUser(c.app.SetAvatar(c.r.Context(), c.actor, in.Image))
}

func removeAvatar(c *request) (any, error) {
	return changedUser(c.app.RemoveAvatar(c.r.Context(), c.actor))
}

func getAvatar(c *request) (any, error) {
	image, err := c.app.Avatar(c.r.Context(), c.actor, c.pathID("id"))
	return jpegImage(image), err
}

func getVersion(c *request) (any, error) {
	return map[string]string{"version": c.updates.Version(), "update": c.updates.Newer()}, nil
}
