<div align="center">

<img src="web/public/icon.svg" width="88" alt="">

# Habit Tracker

**Every habit gets its own year in squares.**<br>
Self-hosted, for you and the people who keep you going.

[![Release](https://img.shields.io/github/v/release/bueckerlars/habit-tracker?sort=semver)](https://github.com/bueckerlars/habit-tracker/releases)
[![Image](https://img.shields.io/badge/ghcr.io-habit--tracker-2496ED?logo=docker&logoColor=white)](https://github.com/bueckerlars/habit-tracker/pkgs/container/habit-tracker)
[![License](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)

[Quick start](#quick-start) · [Configuration](#configuration) · [Running it](#running-it) · [Architecture](#architecture) · [Development](#development)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/today-dark.png">
  <img src="docs/images/today-light.png" alt="Today page with a year grid for each habit" width="840">
</picture>

</div>

## Features

**Habits**

- 🟩 **Year grids** like GitHub's activity graph, one per habit, with shades for partial progress
- 🔥 **Honest streaks** for daily habits, fixed weekdays or "3× per week". Changing a schedule never rewrites your past.
- 🔢 **Counts and targets** with units and your own amounts, such as 2,000 ml in glasses of 250 and bottles of 500, or a simple checkmark
- 🚭 **Habits to quit**: log a relapse, the streak counts the days without one
- 🌅 **Times of day and categories** to keep a long list in order
- 🏖️ **Breaks** for holidays and sick days that never break a streak
- 📝 **Private notes** for a day that only you can see
- ⏰ **Reminders** as push notifications, one time per habit and only while it is still open
- 📴 **Works offline**: check off without a connection, it is sent later
- 📊 **Statistics** with a grid over all habits, your weekdays, milestones, and a year in review to share as an image

**Together**

- 👥 **Groups** to track a habit together or share your own. Everything is private until you share it.
- 📷 **Photos** as proof for an entry, collected in a feed for your groups
- 👏 **Reactions and comments**, with replies, likes and a notifications page
- 📏 **Own targets** in group habits, for those who want to do more or less than the rest
- 🎯 **Shared goals and challenges** for a group and a period, without rankings
- 👉 **Nudges** for group members who still have something open today

**Self-hosted**

- 📦 **One small image**, about 18 MB, with SQLite inside and no other services
- 🔑 **Accounts under your control**: registration closed, open or by one-time invite link, login with password or passkey, and a list of your devices
- 📤 **Your data is yours**: export and import, and daily backups if you name a folder
- 🔌 **[API](docs/API.md)** with tokens for Home Assistant, Apple Shortcuts and your own scripts
- 📱 **Mobile and desktop** layouts in English and German, light and dark, installable to the home screen

<div align="center">
  <img src="docs/images/mobile-today.png" alt="Today on a phone" width="200">
  <img src="docs/images/mobile-feed.png" alt="Feed with a photo and comments on a phone" width="200">
  <img src="docs/images/mobile-group.png" alt="Group on a phone" width="200">
  <img src="docs/images/mobile-habit.png" alt="Habit details on a phone" width="200">
</div>

## Quick start

Download [`compose.yaml`](compose.yaml) and start it:

```sh
docker compose up -d
```

Or without Compose:

```sh
docker run -d --name habit-tracker -p 8080:8080 -v habits:/data ghcr.io/bueckerlars/habit-tracker:latest
```

Open http://localhost:8080 and create your account.

> [!IMPORTANT]
> The first account becomes admin. Create it before others can reach the app. Registration is closed afterwards, until you change it in the settings under “Registration”.

## Configuration

Everything works without configuration. To change something, set environment variables, or copy [`.env.example`](.env.example) to `.env` next to `compose.yaml`.

| Variable | Default | Description |
| --- | --- | --- |
| `HABIT_TRACKER_LISTEN_ADDR` | `:8080` | Address to listen on, as `host:port` |
| `HABIT_TRACKER_DATABASE_PATH` | `habits.db`, in Docker `/data/habits.db` | SQLite database file |
| `HABIT_TRACKER_BACKUP_PATH` | none | Folder for daily backups, such as `/data/backups`. Without it there are none. |
| `HABIT_TRACKER_BACKUP_KEEP` | `7` | How many backups to keep, at least 1 |
| `HABIT_TRACKER_TRUSTED_PROXIES` | none | IP addresses or networks of your reverse proxies, such as `172.16.0.0/12` |
| `HABIT_TRACKER_UPDATE_CHECK` | `true` | Ask GitHub twice a day for a newer version and show it in the app |
| `HABIT_TRACKER_SESSION_LIFETIME` | `720h` | How long a login stays valid |
| `HABIT_TRACKER_SESSION_COOKIE_SECURE` | `auto` | Send the session cookie over HTTPS only: `auto`, `always` or `never` |
| `HABIT_TRACKER_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. `debug` also logs every API request. |
| `HABIT_TRACKER_LOG_FORMAT` | `text` | `text` or `json` |

The app refuses to start with an invalid value and names each one. Registration is not configured here but in the settings of the app.

## Running it

### Updates

```sh
docker compose pull && docker compose up -d
```

The database is migrated at startup.

### HTTPS

Put a reverse proxy in front of the app:

- Let it set `X-Forwarded-Proto: https`, so the session cookie is marked secure. If it cannot, use `HABIT_TRACKER_SESSION_COOKIE_SECURE=always`.
- List it in `HABIT_TRACKER_TRUSTED_PROXIES`. Otherwise all visitors look like the same client, and a stranger could use up the login attempts for your username.
- Allow request bodies of up to 32 MB for imports, or 2 MB for photos alone. nginx only allows 1 MB unless you set `client_max_body_size 32m`.

Passkeys need a domain with HTTPS, or `localhost`; an IP address does not work. They belong to the domain: after moving the app to another one, log in with your password and add them again.

### Reminders and offline use

Both need a domain with HTTPS, or `localhost`, and on an iPhone the app on the home screen. Each person switches notifications on per device in the settings. The server needs no account anywhere, but must reach the push services of the browser makers over HTTPS directly, not through a proxy.

### Backups

Set `HABIT_TRACKER_BACKUP_PATH=/data/backups` to get a copy of the whole database once a day, named by its time in UTC, such as `habits-2026-12-30T0300Z.db`. Other files in the folder are left alone. Every installation needs a folder of its own.

> [!WARNING]
> A backup on the same disk does not help when that disk fails. Mount a folder from another disk into the container, writable for user 1000, or copy the backups elsewhere regularly. They contain password hashes and the key that signs sessions, so keep them private.

To back up by hand, stop the app and copy the database file. While it is running, use `sqlite3 habits.db ".backup copy.db"` instead; a plain copy can miss recent changes.

To restore a backup, stop the app, delete `habits.db-wal` and `habits.db-shm` if they exist, replace `habits.db` with the backup, and start the app again. With Compose:

```sh
docker compose stop
docker run --rm --volumes-from "$(docker compose ps -aq habit-tracker)" alpine sh -c \
  'cd /data && rm -f habits.db-wal habits.db-shm && cp -p backups/habits-2026-12-30T0300Z.db habits.db'
docker compose start
```

This discards everything since the backup, also logouts and new passwords. Afterwards, use “Log out all others” in the settings if a device was lost, repeat password changes, and revoke API tokens again that you had revoked since.

## Architecture

Hexagonal: dependencies only point inwards, and the core knows no technology.

```mermaid
flowchart LR
  browser([Browser]) --> httpapi
  subgraph adapters [internal/adapter]
    httpapi[httpapi<br/>driving]
    sqlite[sqlite<br/>driven]
    bcrypt[bcrypt<br/>driven]
    webauthn[webauthn<br/>driven]
    webpush[webpush<br/>driven]
    github[github<br/>driven]
  end
  subgraph core [Core]
    app[internal/app<br/>use cases and ports] --> domain[internal/domain<br/>entities and rules]
  end
  httpapi --> app
  sqlite -. implements Store and Backups .-> app
  bcrypt -. implements Hasher .-> app
  webauthn -. implements PasskeyVerifier .-> app
  webpush -. implements Push .-> app
  github -. implements Releases .-> app
```

- `internal/domain/`: entities, validation and error codes. `streak/` computes streaks and statistics as a pure function. Uses only the standard library.
- `internal/app/`: one method per use case, including access checks. `ports.go` lists everything the core needs from outside. Each use case runs in one transaction.
- `internal/adapter/httpapi/`: routes, session cookie, and the JSON format (`json.go`)
- `internal/adapter/sqlite/`: SQL, and `migrations/`, run by [goose](https://github.com/pressly/goose) at startup. For a schema change add `0000N_name.sql` with `-- +goose Up` and `-- +goose Down` sections; never edit a released file.
- `internal/adapter/bcrypt/`: password hashing
- `internal/adapter/webpush/`: encrypts and sends push notifications
- `internal/adapter/webauthn/`: checks passkeys, using [go-webauthn](https://github.com/go-webauthn/webauthn)
- `internal/adapter/github/`: asks for the latest release
- `cmd/habit-tracker/`: reads the configuration and connects the core with its adapters

Adapters never import each other. To add an endpoint, write the use case in `internal/app/`, extend the ports only if it needs new storage, then add a handler and a route in `httpapi`. A new error code also needs a text in both `web/src/locales/` files.

The frontend in `web/src/` is layered as well: `features/` → `components/` → `lib/` → `locales/`. Among the features, only `groups` may build on `habits`, and `welcome`, the guided start, on all others. `components/ui/` is generated by shadcn-vue.

`make lint` enforces both, see [`.golangci.yml`](.golangci.yml) and [`web/eslint.config.js`](web/eslint.config.js). The product decisions behind it all are in [docs/DECISIONS.md](docs/DECISIONS.md).

## Development

You need Go 1.27, Node 26 and pnpm.

| Command | |
| --- | --- |
| `make dev` | API on :8080 and the frontend with hot reload on :5173 |
| `make lint` | Code style, types and architecture rules |
| `make format` | Format everything |
| `make test` | Backend tests against a real SQLite database |
| `make e2e` | Browser tests on desktop and mobile, each with its own server and database |
| `make build` | Single binary with the frontend embedded |

Run `pnpm exec playwright install chromium` in `web/` once before the first `make e2e`. Add shadcn-vue components with `pnpm dlx shadcn-vue@latest add <name>`.

### Release

```sh
git tag v1.2.3 && git push origin v1.2.3
```

This runs all checks, publishes the image for amd64 and arm64 to the GitHub registry and creates a GitHub release with generated notes. A tag like `v1.2.3-rc.1` becomes a pre-release and leaves `latest` alone.

## Roadmap

What is already there is listed in the [releases](https://github.com/bueckerlars/habit-tracker/releases). Planned next: importing activities from Strava.

## License

[AGPL-3.0](LICENSE). You may use, change and share the app. If you let others use a changed version, also over a network, you must offer them its source code under the same license.
