package httpapi

import "habit-tracker/internal/domain"

func listAPITokens(c *request) (any, error) {
	tokens, err := c.app.APITokens(c.r.Context(), c.actor)
	return mapAll(tokens, func(t domain.APIToken) apiTokenJSON {
		return apiTokenJSON{t.ID, t.Name, t.CanLog, t.CreatedAt, t.LastUsed}
	}), err
}

func createAPIToken(c *request) (any, error) {
	in, err := decode[struct {
		Name     string
		CanLog   bool `json:"can_log"`
		Password string
	}](c)
	if err != nil {
		return nil, err
	}
	token, err := c.app.CreateAPIToken(c.r.Context(), c.actor, in.Name, in.CanLog, in.Password)
	return map[string]string{"token": token}, err
}

func revokeAPIToken(c *request) (any, error) {
	return nil, c.app.RevokeAPIToken(c.r.Context(), c.actor, c.pathID("id"))
}
