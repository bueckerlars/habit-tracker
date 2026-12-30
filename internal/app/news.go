package app

import (
	"context"
	"errors"
	"time"

	"habit-tracker/internal/domain"
)

const (
	newsLimit = 200
	oldNews   = 20 // how many are shown if nothing is unseen
)

// News is something others did with the actor's entries and comments, or a nudge.
type News struct {
	domain.News
	Unseen bool
}

// HasNews reports whether something happened since the actor last read the news.
func (a *App) HasNews(ctx context.Context, actor Actor) (bool, error) {
	return view(ctx, a, func(tx Tx) (bool, error) {
		seen, latest, err := latestNews(tx, actor)
		return len(latest) > 0 && latest[0].CreatedAt.After(seen), err
	})
}

// ReadNews returns the latest news and marks everything as seen.
func (a *App) ReadNews(ctx context.Context, actor Actor) ([]News, error) {
	return query(ctx, a, func(tx Tx) ([]News, error) {
		seen, latest, err := latestNews(tx, actor)
		if err != nil {
			return nil, err
		}
		news := []News{}
		for i, n := range latest {
			unseen := n.CreatedAt.After(seen)
			if i >= oldNews && !unseen {
				break
			}
			if err := hideAvatar(tx, actor, &n.User); err != nil {
				return nil, err
			}
			news = append(news, News{n, unseen})
		}
		if len(news) == 0 || !news[0].Unseen {
			return news, nil
		}
		return news, tx.SetNewsSeen(actor.UserID, latest[0].CreatedAt)
	})
}

// latestNews leaves out entries of others that the actor may no longer see.
func latestNews(tx Tx, actor Actor) (seen time.Time, latest []domain.News, err error) {
	if seen, err = tx.NewsSeen(actor.UserID); err != nil {
		return
	}
	all, err := tx.News(actor.UserID, newsLimit)
	if err != nil {
		return
	}
	for _, n := range all {
		if n.Kind == domain.NewsNudge {
			latest = append(latest, n)
			continue
		}
		_, err = visibleEntry(tx, actor, domain.EntryID{HabitID: n.HabitID, UserID: n.Owner.ID, Day: n.Day})
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			return
		}
		latest = append(latest, n)
	}
	return seen, latest, nil
}
