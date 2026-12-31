package httpapi

func listGroups(c *request) (any, error) {
	groups, err := c.app.Groups(c.r.Context(), c.actor)
	return mapAll(groups, toGroup), err
}

func getGroup(c *request) (any, error) {
	d, err := c.app.Group(c.r.Context(), c.actor, c.pathID("id"))
	return toGroupDetail(d), err
}

func createGroup(c *request) (any, error) {
	in, err := decode[struct{ Name string }](c)
	if err != nil {
		return nil, err
	}
	g, err := c.app.CreateGroup(c.r.Context(), c.actor, in.Name)
	return toGroup(g), err
}

func renameGroup(c *request) (any, error) {
	in, err := decode[struct{ Name string }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.RenameGroup(c.r.Context(), c.actor, c.pathID("id"), in.Name)
}

func deleteGroup(c *request) (any, error) {
	return nil, c.app.DeleteGroup(c.r.Context(), c.actor, c.pathID("id"))
}

func renewJoinToken(c *request) (any, error) {
	return nil, c.app.RenewJoinToken(c.r.Context(), c.actor, c.pathID("id"))
}

func transferGroup(c *request) (any, error) {
	in, err := decode[struct {
		UserID int64 `json:"user_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.TransferGroup(c.r.Context(), c.actor, c.pathID("id"), in.UserID)
}

func createGroupHabit(c *request) (any, error) {
	in, err := decode[detailsJSON](c)
	if err != nil {
		return nil, err
	}
	p, err := c.app.CreateGroupHabit(c.r.Context(), c.actor, c.pathID("id"), in.details())
	return toProgress(p), err
}

func getMemberHabit(c *request) (any, error) {
	mp, err := c.app.MemberHabit(c.r.Context(), c.actor, c.pathID("id"), c.habitID("habit"), c.pathID("user"))
	return toMemberProgress(mp), err
}

func removeMember(c *request) (any, error) {
	return nil, c.app.RemoveMember(c.r.Context(), c.actor, c.pathID("id"), c.pathID("user"))
}

func nudge(c *request) (any, error) {
	return nil, c.app.Nudge(c.r.Context(), c.actor, c.pathID("id"), c.pathID("user"))
}

func previewJoin(c *request) (any, error) {
	g, err := c.app.PreviewJoin(c.r.Context(), c.r.PathValue("token"))
	return toGroup(g), err
}

func joinGroup(c *request) (any, error) {
	g, err := c.app.JoinGroup(c.r.Context(), c.actor, c.r.PathValue("token"))
	return toGroup(g), err
}
