package app

import (
	"cmp"
	"context"
	"slices"

	"habit-tracker/internal/domain"
)

// Entry is one logged day with everything attached to it.
type Entry struct {
	Count     int
	Photo     domain.Photo
	Reactions []domain.Reaction
	Comments  []domain.Comment
}

// visibleEntry returns the habit of an entry the actor may see: their
// own, one in a group habit, or one in a habit shared with a group they are in.
// Whoever sees an entry sees everything attached to it.
func visibleEntry(tx Tx, actor Actor, e domain.EntryID) (h domain.Habit, err error) {
	if h, err = tx.Habit(e.HabitID); err != nil {
		return
	}
	if e.UserID != actor.UserID {
		if err = requireVisible(tx, actor, h); err != nil {
			return
		}
	}
	_, err = tx.EntryCount(e) // must exist
	return
}

// requireVisible hides a habit's entries from everyone they are not shared with.
func requireVisible(tx Tx, actor Actor, h domain.Habit) error {
	if h.Group != nil {
		return requireMember(tx, h.Group.ID, actor.UserID)
	}
	if h.Archived {
		return domain.ErrNotFound
	}
	groups, err := tx.Shares(h.ID)
	if err != nil {
		return err
	}
	for _, g := range groups {
		if member, err := tx.IsMember(g, actor.UserID); err != nil || member {
			return err
		}
	}
	return domain.ErrNotFound
}

func (a *App) Entry(ctx context.Context, actor Actor, id domain.EntryID) (FeedItem, error) {
	return view(ctx, a, func(tx Tx) (FeedItem, error) {
		if _, err := visibleEntry(tx, actor, id); err != nil {
			return FeedItem{}, err
		}
		return loadFeedItem(tx, actor, id)
	})
}

// loadEntry leaves the access check to the caller.
func loadEntry(tx Tx, actor Actor, id domain.EntryID) (e Entry, err error) {
	if e.Count, err = tx.EntryCount(id); err != nil {
		return
	}
	if e.Photo, err = tx.Photo(id); err != nil {
		return
	}
	if e.Reactions, err = tx.Reactions(id); err != nil {
		return
	}
	if e.Comments, err = tx.Comments(id); err != nil {
		return
	}
	likes, err := tx.CommentLikes(id)
	if err != nil {
		return
	}
	for i := range e.Comments {
		e.Comments[i].Likes = likes[e.Comments[i].ID]
		if err = hideAvatar(tx, actor, &e.Comments[i].User); err != nil {
			return
		}
	}
	return
}

// hideAvatar removes a picture that Avatar would refuse: comments can come from
// people in other groups the habit is shared with.
func hideAvatar(tx Tx, actor Actor, m *domain.Member) error {
	if m.Avatar == "" || m.ID == actor.UserID {
		return nil
	}
	common, err := tx.ShareGroup(actor.UserID, m.ID)
	if err == nil && !common {
		m.Avatar = ""
	}
	return err
}

// React adds or removes one of the actor's reactions. Archived habits accept no new ones.
func (a *App) React(ctx context.Context, actor Actor, id domain.EntryID, emoji string, on bool) error {
	return a.run(ctx, func(tx Tx) error {
		if err := domain.CheckReaction(emoji); err != nil {
			return err
		}
		h, err := visibleEntry(tx, actor, id)
		if err != nil {
			return err
		}
		if !on {
			return tx.RemoveReaction(id, actor.UserID, emoji)
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		return tx.AddReaction(id, actor.UserID, emoji, a.now())
	})
}

// Comment adds a comment of the actor, as an answer to another one unless replyTo is 0. Archived habits accept no new ones.
func (a *App) Comment(ctx context.Context, actor Actor, id domain.EntryID, text string, replyTo int64) error {
	return a.run(ctx, func(tx Tx) error {
		c := domain.Comment{User: domain.Member{ID: actor.UserID}, Text: text, CreatedAt: a.now()}
		if err := c.Normalize(); err != nil {
			return err
		}
		h, err := visibleEntry(tx, actor, id)
		if err != nil {
			return err
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		comments, err := tx.Comments(id)
		if err != nil {
			return err
		}
		if len(comments) >= domain.MaxComments {
			return domain.ErrTooManyComments
		}
		if replyTo != 0 {
			target, err := findComment(comments, replyTo)
			if err != nil {
				return err
			}
			c.ParentID, c.ReplyTo = cmp.Or(target.ParentID, target.ID), target.User
		}
		return tx.AddComment(id, c)
	})
}

func findComment(comments []domain.Comment, id int64) (domain.Comment, error) {
	i := slices.IndexFunc(comments, func(c domain.Comment) bool { return c.ID == id })
	if i < 0 {
		return domain.Comment{}, domain.ErrNotFound
	}
	return comments[i], nil
}

// LikeComment adds or removes the actor's like. Archived habits accept no new ones.
func (a *App) LikeComment(ctx context.Context, actor Actor, id domain.EntryID, commentID int64, on bool) error {
	return a.run(ctx, func(tx Tx) error {
		h, err := visibleEntry(tx, actor, id)
		if err != nil {
			return err
		}
		comments, err := tx.Comments(id)
		if err != nil {
			return err
		}
		if _, err := findComment(comments, commentID); err != nil {
			return err
		}
		if !on {
			return tx.UnlikeComment(commentID, actor.UserID)
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		return tx.LikeComment(commentID, actor.UserID, a.now())
	})
}

// DeleteComment is for the author and for whoever owns the entry. The replies go with it.
func (a *App) DeleteComment(ctx context.Context, actor Actor, id domain.EntryID, commentID int64) error {
	return a.run(ctx, func(tx Tx) error {
		if _, err := visibleEntry(tx, actor, id); err != nil {
			return err
		}
		comments, err := tx.Comments(id)
		if err != nil {
			return err
		}
		c, err := findComment(comments, commentID)
		if err != nil {
			return err
		}
		if actor.UserID != c.User.ID && actor.UserID != id.UserID {
			return domain.ErrForbidden
		}
		return tx.DeleteComment(c.ID)
	})
}

// SetPhoto adds a photo to one of the actor's entries. An existing one is only lost with replace.
func (a *App) SetPhoto(ctx context.Context, actor Actor, id domain.EntryID, image []byte, replace bool) error {
	if err := domain.CheckPhoto(image); err != nil {
		return err
	}
	photo := domain.Photo{Entry: id, Version: hashToken(string(image))[:16]}
	return a.run(ctx, func(tx Tx) error {
		h, err := ownEntry(tx, actor, id)
		if err != nil {
			return err
		}
		if h.Archived {
			return domain.ErrForbidden
		}
		old, err := tx.Photo(id)
		if err != nil {
			return err
		}
		if old.Version != "" && !replace {
			return domain.ErrEntryInUse
		}
		if old.Version == "" {
			count, err := tx.CountPhotos(actor.UserID)
			if err != nil {
				return err
			}
			if count >= domain.MaxPhotos {
				return domain.ErrTooManyPhotos
			}
		}
		return tx.SavePhoto(photo, image, a.now())
	})
}

func (a *App) RemovePhoto(ctx context.Context, actor Actor, id domain.EntryID) error {
	return a.run(ctx, func(tx Tx) error {
		if _, err := ownEntry(tx, actor, id); err != nil {
			return err
		}
		return tx.DeletePhoto(id)
	})
}

func ownEntry(tx Tx, actor Actor, id domain.EntryID) (domain.Habit, error) {
	h, err := visibleEntry(tx, actor, id)
	if err == nil && id.UserID != actor.UserID {
		err = domain.ErrForbidden
	}
	return h, err
}

// Photo returns the image to everyone who may see the entry.
func (a *App) Photo(ctx context.Context, actor Actor, id domain.EntryID) ([]byte, error) {
	return view(ctx, a, func(tx Tx) ([]byte, error) {
		if _, err := visibleEntry(tx, actor, id); err != nil {
			return nil, err
		}
		return tx.PhotoImage(id)
	})
}

// requireUnused protects what is attached to an entry from being deleted by accident.
func requireUnused(tx Tx, id domain.EntryID) error {
	photo, err := tx.Photo(id)
	if err != nil {
		return err
	}
	reactions, err := tx.Reactions(id)
	if err != nil {
		return err
	}
	comments, err := tx.Comments(id)
	if err != nil {
		return err
	}
	if photo.Version != "" || len(reactions)+len(comments) > 0 {
		return domain.ErrEntryInUse
	}
	return nil
}
