package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"habit-tracker/internal/adapter/httpapi"
)

// Every variable is documented in .env.example and in the README.
const envPrefix = "HABIT_TRACKER_"

type config struct {
	listenAddr   string
	databasePath string
	logLevel     slog.Level
	logFormat    string
	session      httpapi.SessionConfig
}

// loadConfig reads the environment through getenv and reports all invalid
// values at once. An empty variable counts as not set.
func loadConfig(getenv func(string) string) (c config, err error) {
	get := func(name, fallback string) string { return cmp.Or(getenv(envPrefix+name), fallback) }
	invalid := func(name, want string) {
		err = errors.Join(err, fmt.Errorf("%s%s=%q is invalid: use %s", envPrefix, name, get(name, ""), want))
	}

	c.listenAddr = get("LISTEN_ADDR", ":8080")
	c.databasePath = get("DATABASE_PATH", "habits.db")

	if c.logLevel.UnmarshalText([]byte(get("LOG_LEVEL", "info"))) != nil {
		invalid("LOG_LEVEL", "debug, info, warn or error")
	}
	c.logFormat = get("LOG_FORMAT", "text")
	if c.logFormat != "text" && c.logFormat != "json" {
		invalid("LOG_FORMAT", "text or json")
	}

	lifetime, parseErr := time.ParseDuration(get("SESSION_LIFETIME", "720h"))
	if parseErr != nil || lifetime < time.Minute {
		invalid("SESSION_LIFETIME", "a duration of at least 1m, such as 24h")
	}
	c.session.Lifetime = lifetime
	c.session.SecureCookie = httpapi.SecureCookie(get("SESSION_COOKIE_SECURE", string(httpapi.SecureAuto)))
	switch c.session.SecureCookie {
	case httpapi.SecureAuto, httpapi.SecureAlways, httpapi.SecureNever:
	default:
		invalid("SESSION_COOKIE_SECURE", "auto, always or never")
	}
	return c, err
}

func (c config) logger(w io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{Level: c.logLevel}
	if c.logFormat == "json" {
		return slog.New(slog.NewJSONHandler(w, options))
	}
	return slog.New(slog.NewTextHandler(w, options))
}
