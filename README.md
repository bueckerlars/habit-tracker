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

[Quick start](#quick-start) · [Configuration](#configuration) · [Architecture](#architecture) · [Development](#development)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/today-dark.png">
  <img src="docs/images/today-light.png" alt="Today page with a year grid for each habit" width="840">
</picture>

</div>

## Features

- 🟩 **Year grids** like GitHub's activity graph, one per habit, with shades for partial progress
- 🔥 **Honest streaks** for daily habits, fixed weekdays or "3× per week". Changing a schedule never rewrites your past, and archiving pauses a streak.
- 🏖️ **Breaks** for holidays and sick days, for one habit or all of them, also afterwards
- 📝 **Private notes** for a day that only you can see
- 🔢 **Counts and targets**, such as 8 glasses of water, or a simple checkmark
- 👥 **Groups** to track a habit together or share your own. Everything is private until you share it.
- 📷 **Photos** as proof for an entry, shrunk in the browser and without their location
- 🖼️ **Feed** with the latest photos from your groups, to react and comment right there
- 👏 **Reactions and comments** on the entries in your groups, with replies and likes
- ⏰ **Reminders** as push notifications, one time per habit and only while it is still open
- 📴 **Works offline**: check off without a connection, it is sent later
- 👉 **Nudges** for group members who still have something open today
- 🔔 **Notifications** page with what others left for you, each leading to the entry
- 🙂 **Profiles** with a picture and a few words about you, visible to your groups
- 📱 **Mobile and desktop** layouts, installable to the home screen
- 🌍 **English and German**, light and dark
- 🔑 **Registration under your control**: closed, open, or by one-time invite link
- 🗝️ **Passkeys**: log in with fingerprint, face or device PIN, next to the password
- 📤 **Your data is yours**: export everything as JSON, CSV and photos, and import it on another server
- 🖥️ **List of your devices**, each of which you can log out from afar
- 💾 **Daily backups** of the database, if you name a folder
- 📦 **One small image**, about 18 MB, with SQLite inside and no other services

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

**HTTPS:** put a reverse proxy in front and let it set `X-Forwarded-Proto: https`, so the session cookie is marked secure. If it cannot set the header, use `HABIT_TRACKER_SESSION_COOKIE_SECURE=always`. Also list the proxy in `HABIT_TRACKER_TRUSTED_PROXIES`. Otherwise all visitors look like the same client, and a stranger could use up the login attempts for your username. Photos need request bodies of up to 2 MB. Imports of large histories can reach 32 MB. nginx only allows 1 MB unless you set `client_max_body_size 32m`.

**Reminders and offline use** need HTTPS too, or `localhost`, and on an iPhone the app on the home screen. Each person switches notifications on per device in the settings. The server needs no account anywhere, but must reach the push services of the browser makers over HTTPS directly, not through a proxy.

**Passkeys** work without configuration, but browsers only allow them on a domain with HTTPS or on `localhost`, not on an IP address. They belong to the domain: after moving the app to another one, log in with your password and add them again.

**Backup:** set `HABIT_TRACKER_BACKUP_PATH=/data/backups` to get a copy of the whole database once a day, named by its time in UTC, such as `habits-2026-12-30T0300Z.db`. The newest 7 are kept. Other files in the folder are left alone. Every installation needs a folder of its own.

A backup on the same disk does not help when that disk fails. Mount a folder from another disk into the container, writable for user 1000, and use its path there, or copy the backups elsewhere regularly. They contain password hashes and the key that signs sessions, so keep them private.

To back up by hand, stop the app and copy the database file. While it is running, use `sqlite3 habits.db ".backup copy.db"` instead; a plain copy can miss recent changes.

To restore a backup, stop the app, delete `habits.db-wal` and `habits.db-shm` if they exist, replace `habits.db` with the backup, and start the app again. This discards everything since the backup, also logouts and new passwords: afterwards, use “Log out all others” in the settings if a device was lost, and repeat password changes. With Compose:

```sh
docker compose stop
docker run --rm --volumes-from "$(docker compose ps -aq habit-tracker)" alpine sh -c \
  'cd /data && rm -f habits.db-wal habits.db-shm && cp -p backups/habits-2026-12-30T0300Z.db habits.db'
docker compose start
```

**Updates:** `docker compose pull && docker compose up -d`. The database is migrated at startup.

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

- [x] Reactions
- [x] Comments
- [x] Photos as proof for an entry
- [x] A feed with the photos from your groups
- [x] Notifications about new reactions and comments
- [x] Replies to comments and likes
- [x] A guided start, templates, breaks for holidays and sick days, private notes
- [x] Export and import, automatic backups, a list of your devices
- [x] Reminders by push notification, checking off while offline, nudges in groups
- [ ] 0.7: habits to quit, units and steps, times of day and categories
- [ ] 0.8: a grid over all habits, weekday patterns, milestones, a year in review
- [ ] 0.9: shared goals and challenges in groups, API tokens

## License

[AGPL-3.0](LICENSE). You may use, change and share the app. If you let others use a changed version, also over a network, you must offer them its source code under the same license.
