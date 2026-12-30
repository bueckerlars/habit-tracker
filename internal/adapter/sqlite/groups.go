package sqlite

import "habit-tracker/internal/domain"

const selectGroup = `SELECT g.id, g.name, g.owner_id, g.join_token, (SELECT count(*) FROM group_members WHERE group_id = g.id) FROM groups g `

func groupFields(g *domain.Group) []any {
	return []any{&g.ID, &g.Name, &g.OwnerID, &g.JoinToken, &g.MemberCount}
}

func (t tx) Group(id int64) (domain.Group, error) {
	return get(t, groupFields, selectGroup+`WHERE g.id = ?`, id)
}

func (t tx) GroupByToken(joinToken string) (domain.Group, error) {
	return get(t, groupFields, selectGroup+`WHERE g.join_token = ?`, joinToken)
}

func (t tx) GroupsOf(userID int64) ([]domain.Group, error) {
	return list(t, groupFields, selectGroup+`JOIN group_members m ON m.group_id = g.id WHERE m.user_id = ? ORDER BY g.name COLLATE NOCASE`, userID)
}

func (t tx) GroupsOwnedBy(userID int64) ([]domain.Group, error) {
	return list(t, groupFields, selectGroup+`WHERE g.owner_id = ?`, userID)
}

func (t tx) AddGroup(g domain.Group) (int64, error) {
	return t.insert(`INSERT INTO groups (name, owner_id, join_token) VALUES (?, ?, ?)`, g.Name, g.OwnerID, g.JoinToken)
}

func (t tx) UpdateGroup(g domain.Group) error {
	return t.exec(`UPDATE groups SET name = ?, owner_id = ?, join_token = ? WHERE id = ?`, g.Name, g.OwnerID, g.JoinToken, g.ID)
}

func (t tx) DeleteGroup(id int64) error { return t.exec(`DELETE FROM groups WHERE id = ?`, id) }

func (t tx) Members(groupID int64) ([]domain.Member, error) {
	return list(t, func(m *domain.Member) []any { return []any{&m.ID, &m.Username, &m.Description, &m.Avatar} },
		`SELECT u.id, u.username, u.description, u.avatar FROM group_members m JOIN users u ON u.id = m.user_id WHERE m.group_id = ? ORDER BY m.id`, groupID)
}

func (t tx) IsMember(groupID, userID int64) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID)
}

func (t tx) ShareGroup(userID, otherID int64) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM group_members a JOIN group_members b ON b.group_id = a.group_id
		WHERE a.user_id = ? AND b.user_id = ?)`, userID, otherID)
}

func (t tx) AddMember(groupID, userID int64) error {
	return t.exec(`INSERT OR IGNORE INTO group_members (group_id, user_id) VALUES (?, ?)`, groupID, userID)
}

func (t tx) RemoveMember(groupID, userID int64) error {
	return t.exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID)
}
