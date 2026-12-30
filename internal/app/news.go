package app

import (
	"context"
	"time"

	"habit-tracker/internal/domain"
)

const newsLimit = 20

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
		news := make([]News, len(latest))
		for i, n := range latest {
			if err := hideAvatar(tx, actor, &n.User); err != nil {
				return nil, err
			}
			news[i] = News{n, n.CreatedAt.After(seen)}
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
