package httpapi

import "habit-tracker/internal/domain"

func getStatus(c *request) (any, error) {
	mode, err := c.app.RegistrationMode(c.r.Context())
	result := map[string]any{"registration": mode, "user": nil}
	if c.user.ID != 0 {
		result["user"] = toUser(c.user)
	}
	return result, err
}

func (c *request) clientIP() string { return clientIP(c.r, c.config.TrustedProxies) }

// signIn answers a successful registration, login or reset.
func (c *request) signIn(u domain.User, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return toUser(u), c.startSession(u)
}

func register(c *request) (any, error) {
	in, err := decode[struct{ Username, Password, Invite string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.Register(c.r.Context(), c.clientIP(), in.Username, in.Password, in.Invite))
}

func login(c *request) (any, error) {
	in, err := decode[struct{ Username, Password string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.Login(c.r.Context(), c.clientIP(), in.Username, in.Password))
}

func resetPassword(c *request) (any, error) {
	in, err := decode[struct{ Token, Password string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.ResetPassword(c.r.Context(), c.clientIP(), in.Token, in.Password))
}

func logout(c *request) (any, error) {
	if c.user.ID != 0 {
		if err := c.app.Logout(c.r.Context(), c.session); err != nil {
			return nil, err
		}
	}
	c.endSession()
	return nil, nil
}

func changePassword(c *request) (any, error) {
	in, err := decode[struct{ Current, New string }](c)
	if err != nil {
		return nil, err
	}
	u, err := c.app.ChangePassword(c.r.Context(), c.actor, in.Current, in.New)
	if err != nil {
		return nil, err
	}
	return nil, c.startSession(u)
}

func deleteMe(c *request) (any, error) {
	in, err := decode[struct{ Password string }](c)
	if err != nil {
		return nil, err
	}
	if err := c.app.DeleteOwnAccount(c.r.Context(), c.actor, in.Password); err != nil {
		return nil, err
	}
	c.endSession()
	return nil, nil
}

func getAdmin(c *request) (any, error) {
	o, err := c.app.AdminOverview(c.r.Context(), c.actor)
	return map[string]any{
		"registration": o.Registration,
		"users":        mapAll(o.Users, toUser),
		"invites":      mapAll(o.Invites, toInvite),
	}, err
}

func setMode(c *request) (any, error) {
	in, err := decode[struct{ Mode domain.RegistrationMode }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetRegistrationMode(c.r.Context(), c.actor, in.Mode)
}

func createInvite(c *request) (any, error) {
	token, err := c.app.CreateInvite(c.r.Context(), c.actor)
	return map[string]string{"token": token}, err
}

func deleteInvite(c *request) (any, error) {
	return nil, c.app.DeleteInvite(c.r.Context(), c.actor, c.pathID("id"))
}

func createReset(c *request) (any, error) {
	token, err := c.app.CreateReset(c.r.Context(), c.actor, c.pathID("id"))
	return map[string]string{"token": token}, err
}

func setAdmin(c *request) (any, error) {
	in, err := decode[struct{ Admin bool }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetAdmin(c.r.Context(), c.actor, c.pathID("id"), in.Admin)
}

func deleteUser(c *request) (any, error) {
	return nil, c.app.DeleteUser(c.r.Context(), c.actor, c.pathID("id"))
}
