package httpapi

import (
	"encoding/base64"
	"strings"

	"habit-tracker/internal/domain"
)

func getPushKey(c *request) (any, error) {
	return struct {
		Key string `json:"key"`
	}{c.app.PushKey()}, nil
}

// subscribe takes a PushSubscription as browsers turn it into JSON, with the language of the device.
func subscribe(c *request) (any, error) {
	in, err := decode[struct {
		Endpoint string
		Keys     struct{ P256dh, Auth string }
		Locale   string
	}](c)
	if err != nil {
		return nil, err
	}
	bytes := func(s string) []byte {
		b, _ := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "=")) // the core rejects a wrong length
		return b
	}
	return nil, c.app.Subscribe(c.r.Context(), c.session, domain.Subscription{
		Endpoint: in.Endpoint, PublicKey: bytes(in.Keys.P256dh), Auth: bytes(in.Keys.Auth), Locale: in.Locale,
	})
}

func unsubscribe(c *request) (any, error) {
	return nil, c.app.Unsubscribe(c.r.Context(), c.session)
}

func testPush(c *request) (any, error) {
	return nil, c.app.TestPush(c.r.Context(), c.session)
}

func setReminder(c *request) (any, error) {
	in, err := decode[struct{ Time string }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetReminder(c.r.Context(), c.actor, c.habitID("id"), in.Time)
}
