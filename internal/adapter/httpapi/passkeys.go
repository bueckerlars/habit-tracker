package httpapi

import (
	"encoding/json"

	"habit-tracker/internal/app"
)

// origin is the address in the browser, even if a proxy changes the Host header.
func (c *request) origin() string { return c.r.Header.Get("Origin") }

func toPasskeyRequest(r app.PasskeyRequest) map[string]any {
	return map[string]any{"id": r.ID, "options": r.Options}
}

func startPasskeyLogin(c *request) (any, error) {
	r, err := c.app.StartPasskeyLogin(c.origin())
	return toPasskeyRequest(r), err
}

func finishPasskeyLogin(c *request) (any, error) {
	answer, err := decode[json.RawMessage](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.FinishPasskeyLogin(c.r.Context(), c.r.PathValue("request"), answer))
}

func listPasskeys(c *request) (any, error) {
	passkeys, err := c.app.Passkeys(c.r.Context(), c.actor)
	return mapAll(passkeys, toPasskey), err
}

func startPasskeyRegistration(c *request) (any, error) {
	in, err := decode[struct{ Name, Password string }](c)
	if err != nil {
		return nil, err
	}
	r, err := c.app.StartPasskeyRegistration(c.r.Context(), c.actor, c.origin(), in.Name, in.Password)
	return toPasskeyRequest(r), err
}

func finishPasskeyRegistration(c *request) (any, error) {
	answer, err := decode[json.RawMessage](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.FinishPasskeyRegistration(c.r.Context(), c.actor, c.r.PathValue("request"), answer)
}

func deletePasskey(c *request) (any, error) {
	return nil, c.app.DeletePasskey(c.r.Context(), c.actor, c.pathID("id"))
}
