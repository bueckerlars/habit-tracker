package app

import (
	"context"
	"math"
	"slices"

	"habit-tracker/internal/domain"
)

const feedPage = 20

// FeedItem is an entry with everything needed to show it on its own.
type FeedItem struct {
	Entry
	User  domain.Member
	Habit domain.Habit
	// Group through which the viewer sees the habit. Nil if that group is not unique.
	GroupID *int64
}

// Feed returns the latest photos the actor can see through a group, their own
// included, and whether there are more. Before is the photo id to continue from, or 0.
func (a *App) Feed(ctx context.Context, actor Actor, before int64) (items []FeedItem, more bool, err error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	items, err = view(ctx, a, func(tx Tx) ([]FeedItem, error) {
		photos, err := tx.FeedPhotos(actor.UserID, before, feedPage+1)
		if err != nil {
			return nil, err
		}
		if more = len(photos) > feedPage; more {
			photos = photos[:feedPage]
		}
		items := make([]FeedItem, len(photos))
		for i, p := range photos {
			if items[i], err = loadFeedItem(tx, actor, p.Entry); err != nil {
				return nil, err
			}
		}
		return items, nil
	})
	return
}

func loadFeedItem(tx Tx, actor Actor, id domain.EntryID) (item FeedItem, err error) {
	if item.Entry, err = loadEntry(tx, actor, id); err != nil {
		return
	}
	u, err := tx.User(id.UserID)
	if err != nil {
		return
	}
	item.User = domain.Member{ID: u.ID, Username: u.Username, Avatar: u.Avatar}
	if item.Habit, err = tx.Habit(id.HabitID); err != nil {
		return
	}
	item.GroupID, err = feedGroup(tx, actor, item.Habit)
	return
}

// feedGroup is the habit's group, or the one group that shares a personal habit with the viewer.
func feedGroup(tx Tx, actor Actor, h domain.Habit) (*int64, error) {
	if h.Group != nil {
		id := h.Group.ID
		return &id, nil
	}
	shares, err := tx.Shares(h.ID)
	if err != nil {
		return nil, err
	}
	mine, err := tx.GroupsOf(actor.UserID)
	if err != nil {
		return nil, err
	}
	var found *int64
	for _, g := range mine {
		if !slices.Contains(shares, g.ID) {
			continue
		}
		if found != nil {
			return nil, nil
		}
		id := g.ID
		found = &id
	}
	return found, nil
}
