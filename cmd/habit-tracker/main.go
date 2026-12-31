// Command habit-tracker connects the core with its adapters and starts the server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no files but the app

	"habit-tracker/internal/adapter/bcrypt"
	"habit-tracker/internal/adapter/github"
	"habit-tracker/internal/adapter/httpapi"
	"habit-tracker/internal/adapter/sqlite"
	"habit-tracker/internal/adapter/webauthn"
	"habit-tracker/internal/adapter/webpush"
	"habit-tracker/internal/app"
	"habit-tracker/web"
)

// version is set to the release tag at build time.
var version = "dev"

func main() {
	c, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	slog.SetDefault(c.logger(os.Stderr))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, c); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1) //nolint:gocritic // stop has nothing left to do
	}
}

// run serves until ctx ends. Closing the store afterwards moves everything into the database file.
func run(ctx context.Context, c config) (err error) {
	var backups sqlite.Backups
	if c.backupPath != "" {
		if backups, err = sqlite.OpenBackups(c.databasePath, c.backupPath); err != nil {
			return fmt.Errorf("%sBACKUP_PATH=%q is invalid: use a folder that the app can write to: %w", envPrefix, c.backupPath, err)
		}
	}
	store, err := sqlite.Open(ctx, c.databasePath)
	if err != nil {
		return fmt.Errorf("open database %s: %w", c.databasePath, err)
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	secret, err := store.SessionSecret(ctx)
	if err != nil {
		return err
	}
	pushKey, err := store.PushKey(ctx)
	if err != nil {
		return err
	}
	push, err := webpush.New(pushKey)
	if err != nil {
		return err
	}
	core, err := app.New(store, bcrypt.Hasher{}, webauthn.Verifier{}, push, time.Now)
	if err != nil {
		return err
	}
	go core.WatchReminders(ctx)
	updates := app.NewUpdates(version)
	if c.updateCheck {
		go updates.Watch(ctx, github.Releases{URL: github.LatestRelease})
	}
	backupsDone := make(chan struct{})
	go func() {
		defer close(backupsDone)
		if c.backupPath != "" {
			app.WatchBackups(ctx, backups, c.backupKeep)
		}
	}()
	server := &http.Server{
		Addr:              c.listenAddr,
		Handler:           httpapi.New(core, updates, secret, c.http, http.HandlerFunc(web.Serve)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second, // enough for slow phones, but nobody can hold connections forever
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
	}
	server.RegisterOnShutdown(core.Stop)
	slog.Info("server starting", "version", version, "address", c.listenAddr, "database", c.databasePath)
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		slog.Info("server stopping")
		timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second) // Docker kills after 10
		defer cancel()
		err := server.Shutdown(timeout)
		select { // a running backup stops and cleans up
		case <-backupsDone:
		case <-timeout.Done():
		}
		return err
	}
}
