package app

import (
	"context"
	"log/slog"
	"slices"
	"time"
)

const (
	backupInterval = 24 * time.Hour
	// Checking more often than that repeats failed backups and copes with restarts and changed clocks.
	backupCheck = time.Hour
)

// WatchBackups makes a backup once a day until ctx ends and keeps the newest ones.
func WatchBackups(ctx context.Context, backups Backups, keep int) {
	ticker := time.NewTicker(backupCheck)
	defer ticker.Stop()
	for {
		if err := backUp(ctx, backups, keep); err != nil && ctx.Err() == nil {
			slog.Error("backup failed, trying again later", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// backUp does nothing if the newest backup is recent. It removes old ones only after a new one succeeded.
func backUp(ctx context.Context, backups Backups, keep int) error {
	now := time.Now().UTC()
	times, err := backups.Times()
	if err != nil {
		return err
	}
	// Dates in the future come from a wrong clock. They must neither stop new backups nor push them out.
	times = slices.DeleteFunc(times, func(t time.Time) bool { return t.After(now) })
	slices.SortFunc(times, func(a, b time.Time) int { return b.Compare(a) })
	if len(times) > 0 && now.Sub(times[0]) < backupInterval {
		return nil
	}
	if err := backups.Add(ctx, now); err != nil {
		return err
	}
	slog.Info("backup made", "took", time.Since(now).Round(time.Millisecond))
	for _, old := range times[min(keep-1, len(times)):] {
		if err := backups.Remove(old); err != nil {
			return err
		}
	}
	return nil
}
