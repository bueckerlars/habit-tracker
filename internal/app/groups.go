package app

import (
	"context"
	"crypto/rand"
	"errors"

	"habit-tracker/internal/domain"
)

type MemberProgress struct {
	User      domain.Member
	Habit     Progress
	Reactions []domain.Reaction // to today's entry
	Comments  int               // on today's entry
	CanNudge  bool              // something is open today and they accept nudges
	Nudged    bool              // by the actor today; only set with CanNudge
}

func loadMemberProgress(tx Tx, actor Actor, v HabitView, m domain.Member, full bool) (mp MemberProgress, err error) {
	mp.User = m
	if mp.Habit, err = loadProgress(tx, actor, v, m.ID, full); err != nil {
		return
	}
	today := domain.EntryID{HabitID: v.ID, UserID: m.ID, Day: actor.Today}
	if mp.Reactions, err = tx.Reactions(today); err != nil {
		return
	}
	comments, err := tx.Comments(today)
	mp.Comments = len(comments)
	if err == nil && m.ID != actor.UserID && mp.Habit.isOpen() {
		mp.CanNudge, mp.Nudged, err = nudgeState(tx, actor, m.ID)
	}
	return
}

// GroupHabit is a group habit with everyone who takes part in it.
type GroupHabit struct {
	HabitView
	Participants []MemberProgress
	Previous     []PreviousHabit // whose history the actor could take along when joining
}

// GroupDetail is everything a member sees on the group page.
type GroupDetail struct {
	domain.Group // JoinToken is only set for the owner
	Members      []domain.Member
	Habits       []GroupHabit
	Shared       []MemberProgress
	Challenges   []ChallengeProgress // running, then upcoming, then the latest that have ended
}

// requireMember hides groups from everyone else.
func requireMember(tx Tx, groupID, userID int64) error {
	member, err := tx.IsMember(groupID, userID)
	if err == nil && !member {
		err = domain.ErrNotFound
	}
	return err
}

func memberGroup(tx Tx, actor Actor, id int64) (domain.Group, error) {
	if err := requireMember(tx, id, actor.UserID); err != nil {
		return domain.Group{}, err
	}
	return tx.Group(id)
}

func ownedGroup(tx Tx, actor Actor, id int64) (domain.Group, error) {
	g, err := memberGroup(tx, actor, id)
	if err == nil && g.OwnerID != actor.UserID {
		err = domain.ErrForbidden
	}
	return g, err
}

// asOwner runs work in a transaction if the actor owns the group.
func (a *App) asOwner(ctx context.Context, actor Actor, groupID int64, work func(Tx, domain.Group) error) error {
	return a.run(ctx, func(tx Tx) error {
		g, err := ownedGroup(tx, actor, groupID)
		if err != nil {
			return err
		}
		return work(tx, g)
	})
}

func (a *App) Groups(ctx context.Context, actor Actor) ([]domain.Group, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Group, error) { return tx.GroupsOf(actor.UserID) })
}

func (a *App) CreateGroup(ctx context.Context, actor Actor, name string) (domain.Group, error) {
	return query(ctx, a, func(tx Tx) (domain.Group, error) {
		g := domain.Group{OwnerID: actor.UserID, JoinToken: rand.Text()}
		if err := g.Rename(name); err != nil {
			return g, err
		}
		id, err := tx.AddGroup(g)
		if err != nil {
			return g, err
		}
		if err := tx.AddMember(id, actor.UserID); err != nil {
			return g, err
		}
		return tx.Group(id)
	})
}

func (a *App) RenameGroup(ctx context.Context, actor Actor, id int64, name string) error {
	return a.asOwner(ctx, actor, id, func(tx Tx, g domain.Group) error {
		if err := g.Rename(name); err != nil {
			return err
		}
		return tx.UpdateGroup(g)
	})
}

// RenewJoinToken invalidates the current join link.
func (a *App) RenewJoinToken(ctx context.Context, actor Actor, id int64) error {
	return a.asOwner(ctx, actor, id, func(tx Tx, g domain.Group) error {
		g.JoinToken = rand.Text()
		return tx.UpdateGroup(g)
	})
}

// TransferGroup makes another member the owner.
func (a *App) TransferGroup(ctx context.Context, actor Actor, id, newOwnerID int64) error {
	return a.asOwner(ctx, actor, id, func(tx Tx, g domain.Group) error {
		if err := requireMember(tx, g.ID, newOwnerID); err != nil {
			return err
		}
		g.OwnerID = newOwnerID
		return tx.UpdateGroup(g)
	})
}

func (a *App) DeleteGroup(ctx context.Context, actor Actor, id int64) error {
	return a.asOwner(ctx, actor, id, func(tx Tx, g domain.Group) error {
		habits, err := tx.HabitsOfGroup(g.ID)
		if err != nil {
			return err
		}
		for _, h := range habits {
			if err := deleteGroupHabit(tx, actor, h); err != nil {
				return err
			}
		}
		return tx.DeleteGroup(g.ID)
	})
}

// CreateGroupHabit lets the owner define a habit for the whole group.
func (a *App) CreateGroupHabit(ctx context.Context, actor Actor, groupID int64, d domain.Details) (Progress, error) {
	return query(ctx, a, func(tx Tx) (Progress, error) {
		g, err := ownedGroup(tx, actor, groupID)
		if err != nil {
			return Progress{}, err
		}
		return createHabit(tx, actor, &domain.HabitGroup{ID: g.ID, Name: g.Name, OwnerID: g.OwnerID}, d)
	})
}

// RemoveMember lets the owner remove others and members remove themselves.
func (a *App) RemoveMember(ctx context.Context, actor Actor, groupID, userID int64) error {
	return a.run(ctx, func(tx Tx) error {
		g, err := memberGroup(tx, actor, groupID)
		if err != nil {
			return err
		}
		if userID != actor.UserID && g.OwnerID != actor.UserID {
			return domain.ErrForbidden
		}
		if userID == g.OwnerID {
			return domain.ErrOwnerCannotLeave
		}
		if err := requireMember(tx, g.ID, userID); err != nil {
			return err
		}
		habits, err := tx.HabitsOfGroup(g.ID)
		if err != nil {
			return err
		}
		for _, h := range habits {
			if err := detach(tx, actor, h, userID); err != nil {
				return err
			}
		}
		if err := tx.RemoveShares(g.ID, userID); err != nil {
			return err
		}
		if userID != actor.UserID {
			g.JoinToken = rand.Text() // whoever was removed still knows the old link
			if err := tx.UpdateGroup(g); err != nil {
				return err
			}
		}
		return tx.RemoveMember(g.ID, userID)
	})
}

func groupByToken(tx Tx, token string) (domain.Group, error) {
	g, err := tx.GroupByToken(token)
	if errors.Is(err, domain.ErrNotFound) {
		err = domain.ErrBadLink
	}
	return g, err
}

// PreviewJoin returns the group a join link leads to.
func (a *App) PreviewJoin(ctx context.Context, token string) (domain.Group, error) {
	return view(ctx, a, func(tx Tx) (domain.Group, error) { return groupByToken(tx, token) })
}

func (a *App) JoinGroup(ctx context.Context, actor Actor, token string) (domain.Group, error) {
	return query(ctx, a, func(tx Tx) (domain.Group, error) {
		g, err := groupByToken(tx, token)
		if err != nil {
			return g, err
		}
		return g, tx.AddMember(g.ID, actor.UserID)
	})
}

func (a *App) Group(ctx context.Context, actor Actor, id int64) (GroupDetail, error) {
	return view(ctx, a, func(tx Tx) (d GroupDetail, err error) {
		if d.Group, err = memberGroup(tx, actor, id); err != nil {
			return
		}
		if d.OwnerID != actor.UserID {
			d.JoinToken = ""
		}
		if d.Members, err = tx.Members(id); err != nil {
			return
		}
		habits, err := tx.HabitsOfGroup(id)
		if err != nil {
			return
		}
		own, err := habitsWithArchive(tx, actor.UserID)
		if err != nil {
			return
		}
		for _, h := range habits {
			gh, err := loadGroupHabit(tx, actor, own, h, d.Members)
			if err != nil {
				return d, err
			}
			d.Habits = append(d.Habits, gh)
		}
		if d.Challenges, err = loadChallenges(tx, actor, id, d.Members); err != nil {
			return
		}
		for _, m := range d.Members {
			shared, err := tx.SharedHabits(id, m.ID)
			if err != nil {
				return d, err
			}
			for _, h := range shared {
				p, err := loadMemberProgress(tx, actor, HabitView{Habit: h}, m, false)
				if err != nil {
					return d, err
				}
				d.Shared = append(d.Shared, p)
			}
		}
		return
	})
}

func loadGroupHabit(tx Tx, actor Actor, own []domain.Habit, h domain.Habit, members []domain.Member) (GroupHabit, error) {
	v, err := newHabitView(tx, actor, h)
	if err != nil {
		return GroupHabit{}, err
	}
	gh := GroupHabit{HabitView: v}
	if !v.Joined && !v.Archived {
		if gh.Previous, err = previousHabits(tx, actor, own, h); err != nil {
			return gh, err
		}
	}
	for _, m := range members {
		p, err := loadMemberProgress(tx, actor, v, m, false)
		if errors.Is(err, domain.ErrNotFound) {
			continue // has not joined this habit
		} else if err != nil {
			return gh, err
		}
		gh.Participants = append(gh.Participants, p)
	}
	return gh, nil
}

// MemberHabit shows another member's full history, for group habits and shared ones.
func (a *App) MemberHabit(ctx context.Context, actor Actor, groupID int64, habitID string, userID int64) (MemberProgress, error) {
	return view(ctx, a, func(tx Tx) (mp MemberProgress, err error) {
		if _, err = memberGroup(tx, actor, groupID); err != nil {
			return
		}
		u, err := tx.User(userID)
		if err != nil {
			return
		}
		h, err := tx.Habit(habitID)
		if err != nil {
			return
		}
		v := HabitView{Habit: h}
		if h.InGroup(groupID) {
			v, err = newHabitView(tx, actor, h)
		} else {
			err = requireShared(tx, groupID, userID, h.ID)
		}
		if err != nil {
			return
		}
		return loadMemberProgress(tx, actor, v, domain.Member{ID: u.ID, Username: u.Username, Avatar: u.Avatar}, true)
	})
}

// requireShared hides personal habits that the user does not share with the group.
func requireShared(tx Tx, groupID, userID int64, habitID string) error {
	shared, err := tx.SharedHabits(groupID, userID)
	if err != nil {
		return err
	}
	for _, h := range shared {
		if h.ID == habitID {
			return nil
		}
	}
	return domain.ErrNotFound
}
