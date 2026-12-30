package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"habit-tracker/internal/domain"
)

type testPushes struct{ payload string }

func (*testPushes) Key() string { return "public key" }

func (p *testPushes) Send(_ context.Context, s domain.Subscription, payload []byte) error {
	if s.Endpoint != "https://push.example/1" || len(s.PublicKey) != 65 || len(s.Auth) != 16 {
		return domain.ErrNotFound
	}
	p.payload = string(payload)
	return nil
}

func TestPush(t *testing.T) {
	push := &testPushes{}
	s := newServerWith(t, Config{SessionLifetime: 1 << 40}, push)
	u, _ := s.signup("anna")
	if key := u.call(200, "GET", "/me/push", nil)["key"]; key != "public key" {
		t.Errorf("key %v", key)
	}
	u.call(503, "POST", "/me/push/test", nil)
	// what PushSubscription.toJSON returns, with the keys from RFC 8291
	subscription := json.RawMessage(`{"endpoint": "https://push.example/1", "expirationTime": null, "locale": "de", "keys": {
		"p256dh": "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4", "auth": "BTBZMqHH6r4Tts7J_aSIgg"}}`)
	s.call(401, "PUT", "/me/push", subscription)
	u.call(400, "PUT", "/me/push", obj{"endpoint": "https://push.example/1"})
	u.call(200, "PUT", "/me/push", subscription)
	u.call(200, "POST", "/me/push/test", nil)
	if !strings.Contains(push.payload, `"kind":"test"`) || !strings.Contains(push.payload, `"locale":"de"`) {
		t.Errorf("payload %s", push.payload)
	}
	u.call(200, "DELETE", "/me/push", nil)
	u.call(503, "POST", "/me/push/test", nil)
	for range 7 {
		u.call(503, "POST", "/me/push/test", nil)
	}
	u.call(429, "POST", "/me/push/test", nil)
}
