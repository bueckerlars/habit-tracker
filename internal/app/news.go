package app

import (
	"context"
	"time"

	"habit-tracker/internal/domain"
)

const (
	newsLimit = 200
	oldNews   = 20 // how many are shown if nothing is unseen
)

// News is something others left on the actor's entries.
type News struct {
	domain.News
	Unseen bool
}

// HasNews reports whether something happened since the actor last read the news.
func (a *App) HasNews(ctx context.Context, actor Actor) (bool, error) {
	return view(ctx, a, func(tx Tx) (bool, error) {
		seen, latest, err := latestNews(tx, actor, 1)
		return len(latest) > 0 && latest[0].CreatedAt.After(seen), err
	})
}

// ReadNews returns the latest news and marks everything as seen.
func (a *App) ReadNews(ctx context.Context, actor Actor) ([]News, error) {
	return query(ctx, a, func(tx Tx) ([]News, error) {
		seen, latest, err := latestNews(tx, actor, newsLimit)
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

func latestNews(tx Tx, actor Actor, limit int) (seen time.Time, latest []domain.News, err error) {
	if seen, err = tx.NewsSeen(actor.UserID); err != nil {
		return
	}
	latest, err = tx.News(actor.UserID, limit)
	return
}
