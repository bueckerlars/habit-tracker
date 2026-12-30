package httpapi

func createChallenge(c *request) (any, error) {
	in, err := decode[challengeJSON](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.CreateChallenge(c.r.Context(), c.actor, c.pathID("id"), in.challenge(0))
}

func updateChallenge(c *request) (any, error) {
	in, err := decode[challengeJSON](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.UpdateChallenge(c.r.Context(), c.actor, c.pathID("id"), in.challenge(c.pathID("challenge")))
}

func deleteChallenge(c *request) (any, error) {
	return nil, c.app.DeleteChallenge(c.r.Context(), c.actor, c.pathID("id"), c.pathID("challenge"))
}
