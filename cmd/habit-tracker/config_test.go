package main

import (
	"log/slog"
	"net/netip"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"habit-tracker/internal/adapter/httpapi"
)

func load(env map[string]string) (config, error) {
	return loadConfig(func(name string) string { return env[name] })
}

func TestConfigDefaults(t *testing.T) {
	want := config{
		listenAddr: ":8080", databasePath: "habits.db", backupKeep: 7, logLevel: slog.LevelInfo, logFormat: "text", updateCheck: true,
		http: httpapi.Config{SessionLifetime: 30 * 24 * time.Hour, SecureCookie: httpapi.SecureAuto},
	}
	if c, err := load(nil); err != nil || !reflect.DeepEqual(c, want) {
		t.Errorf("got %+v, %v", c, err)
	}
	// Compose passes variables without a value as empty strings.
	if c, err := load(map[string]string{"HABIT_TRACKER_LOG_LEVEL": "", "HABIT_TRACKER_LISTEN_ADDR": ""}); err != nil || !reflect.DeepEqual(c, want) {
		t.Errorf("empty values: got %+v, %v", c, err)
	}
}

func TestConfigFromEnvironment(t *testing.T) {
	c, err := load(map[string]string{
		"HABIT_TRACKER_LISTEN_ADDR":           "127.0.0.1:9000",
		"HABIT_TRACKER_DATABASE_PATH":         "/tmp/x.db",
		"HABIT_TRACKER_BACKUP_PATH":           "/tmp/backups",
		"HABIT_TRACKER_BACKUP_KEEP":           "3",
		"HABIT_TRACKER_LOG_LEVEL":             "debug",
		"HABIT_TRACKER_LOG_FORMAT":            "json",
		"HABIT_TRACKER_UPDATE_CHECK":          "false",
		"HABIT_TRACKER_TRUSTED_PROXIES":       "172.16.0.0/12, 10.0.0.1,::1",
		"HABIT_TRACKER_SESSION_LIFETIME":      "24h",
		"HABIT_TRACKER_SESSION_COOKIE_SECURE": "always",
	})
	want := config{
		listenAddr: "127.0.0.1:9000", databasePath: "/tmp/x.db", backupPath: "/tmp/backups", backupKeep: 3, logLevel: slog.LevelDebug, logFormat: "json",
		http: httpapi.Config{SessionLifetime: 24 * time.Hour, SecureCookie: httpapi.SecureAlways, TrustedProxies: []netip.Prefix{
			netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("10.0.0.1/32"), netip.MustParsePrefix("::1/128"),
		}},
	}
	if err != nil || !reflect.DeepEqual(c, want) {
		t.Errorf("got %+v, %v", c, err)
	}
}

func TestConfigReportsEveryInvalidValue(t *testing.T) {
	env := map[string]string{
		"HABIT_TRACKER_BACKUP_KEEP":           "0",
		"HABIT_TRACKER_LOG_LEVEL":             "loud",
		"HABIT_TRACKER_LOG_FORMAT":            "xml",
		"HABIT_TRACKER_UPDATE_CHECK":          "sometimes",
		"HABIT_TRACKER_TRUSTED_PROXIES":       "proxy.local",
		"HABIT_TRACKER_SESSION_LIFETIME":      "30", // the unit is missing
		"HABIT_TRACKER_SESSION_COOKIE_SECURE": "yes",
	}
	_, err := load(env)
	if err == nil {
		t.Fatal("no error")
	}
	for name, value := range env {
		if !strings.Contains(err.Error(), name+`="`+value+`"`) {
			t.Errorf("%s is missing in: %v", name, err)
		}
	}
	for _, lifetime := range []string{"0s", "-24h", "59s"} {
		if _, err := load(map[string]string{"HABIT_TRACKER_SESSION_LIFETIME": lifetime}); err == nil {
			t.Errorf("lifetime %s was accepted", lifetime)
		}
	}
}

// The documentation must list exactly the variables that are read, with their real defaults.
func TestConfigIsDocumented(t *testing.T) {
	read := map[string]bool{}
	defaults, _ := loadConfig(func(name string) string { read[name] = true; return "" })
	example, err := os.ReadFile("../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	documented := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^#(HABIT_TRACKER_\w+)=(.*)$`).FindAllStringSubmatch(string(example), -1) {
		documented[m[1]] = m[2]
		if !read[m[1]] {
			t.Errorf("%s is documented but not used", m[1])
		}
	}
	for name := range read {
		if _, ok := documented[name]; !ok {
			t.Errorf("%s is missing in .env.example", name)
		}
		if !strings.Contains(string(readme), "`"+name+"`") {
			t.Errorf("%s is missing in the README", name)
		}
	}
	delete(documented, "HABIT_TRACKER_DATABASE_PATH") // shows the default of the image
	if c, err := load(documented); err != nil || !reflect.DeepEqual(c, defaults) {
		t.Errorf("the examples are not the defaults: %+v, %v", c, err)
	}
}
