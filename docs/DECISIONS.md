# Habit Tracker: decisions

Agreed on 2026-12-30, before the first line of code.

## Tech

- **Backend:** Go, standard library router, pure-Go SQLite driver. The built Vue app is embedded, so deployment is one binary or a small Docker image.
- **Architecture:** hexagonal. The core (`domain`, `app`) defines ports; HTTP, SQLite, bcrypt and WebAuthn are adapters around it.
- **Frontend:** Vue 3, TypeScript, Vite, Tailwind CSS, shadcn-vue components.
- **Database:** SQLite. Self-hosted for family and friends.
- **Migrations:** [goose](https://github.com/pressly/goose), versioned SQL files in `internal/adapter/sqlite/migrations/`, embedded in the binary and applied at startup. (Alembic was considered; goose does the same without needing Python in deployment.)
- **Configuration** through environment variables with the prefix `HABIT_TRACKER_`, checked at startup. What an admin changes while running, such as the registration mode, lives in the database.
- **HTTPS** is handled by a reverse proxy.
- **Tests** use a real SQLite database and a real browser instead of mocks. Linting enforces the architecture.
- **Update check:** the server, not the browser, asks GitHub for the latest release twice a day. It can be turned off.
- **Releases** are triggered by a version tag, which publishes the image to the GitHub registry.

## Habits

- A habit has a name, optional description, emoji and one of 8 preset colors. Habits can be reordered. One person can have up to 200, including archived ones.
- A habit is identified by a UUID, in the database as well as in addresses and the API, so that nobody can guess another habit from a number.
- Each day stores a **count** against a **target** (default 1). Counts are whole numbers up to 100,000. A habit can have a **unit**, such as ml, and a **step** that one tap adds. With a unit, the step is the first of up to four amounts to choose from. A new unit also shows on past days; nothing is converted.
- Schedules: **every day**, **specific weekdays**, **X times per week**, or **quit** (see below). Not included: X per month, every N days.
- Any past day can be edited, future days cannot. "Today" follows the device timezone.
- A day lasts **until 4:00**, everywhere: lists, streaks, groups, reminders and the API. What is logged after midnight belongs to the evening before. The hour cannot be changed. Entries from before this rule stay where they are.
- After midnight the Today page says so and can **end the day**. That counts for the account and not for the device, so it needs a connection. Other visible devices switch at once, the rest when they are used again. It can be taken back from the message that follows. What was logged for the next day by then is kept and shows once that day starts.
- What is logged counts for the day that was on the screen, also if another device has ended it.
- Personal habits can be logged for days before they were created; those days use the first schedule, even after a change on the first day.
- **Archive** is the only "stopped" state: hidden from the main view, history kept, read-only, restorable. Permanent deletion is only possible from the archive, with confirmation.

### Year grid

- One grid per habit, one square per day, weeks start on Monday.
- Rolling 12 months by default, with a picker for earlier calendar years.
- Empty means nothing logged, whatever the schedule. Otherwise 4 shades of the habit color by progress; the darkest means target reached.

### Streaks

- A day is completed when its count reaches the target.
- Every day: consecutive completed days.
- Weekdays: consecutive completed _scheduled_ days. Unscheduled days neither break nor extend the streak.
- X per week: consecutive weeks in which the goal was met.
- Today and the current week never break a streak while still running.
- Schedule and target changes apply **from the day of the change**. History keeps its old rules.
  - A week in which the schedule changed can count, but cannot break the streak.
  - When a habit switches between day-based and weekly schedules, the running streak continues and is shown in the new unit (days or weeks).
- Archived time is a pause and never breaks a streak.

### Habits to quit

- An entry is a relapse. The streak counts the finished days since the last one, or since the start: today only counts once it is over. Total and rate count the days without a relapse in the same way.
- Whoever stopped before creating the habit logs the last relapse on that day.
- A habit cannot be turned into one to quit or back, because its entries would change their meaning.
- They are never due, so there are no reminders and no nudges. Breaks do not apply either: being on holiday does not end being smoke-free. Time in the archive counts neither way.
- They work in groups like all others.

### Breaks

- A break is a range of days, for one habit or for all habits of a person, in the past or planned ahead. It can be open-ended and has no reason to fill in.
- It never breaks a streak and does not lower the 30-day rate. Habits on a break are not due but can still be logged, and what is logged counts. The rate shows a dash if nothing was expected.
- A person can have up to 200 breaks.
- It belongs to a person: in group habits it only applies to whoever takes it. Everyone who sees the habit sees that it is paused and which past days were, but no plans and no end date.

### Notes

- One note of up to 1000 characters per habit and day, with or without an entry. Only its author ever sees it, also in groups and shared habits. It is not part of the entry, so removing the entry keeps it.

### Templates

- Eleven ready habits to start from, in the guided start and when creating a habit. They only fill in the form.

### Today list

- Target 1 without a unit: tap to check, tap again to undo.
- Otherwise the same round button shows a plus. Without a unit it adds one step. With one it opens a menu with the amounts of the habit and a field for any other. Count and target stand next to it; tapping them opens the day to correct it. Going beyond the target is allowed.
- Habits not scheduled today, or whose weekly goal was already met, move to a muted "Not due today" section and can still be logged.

- **Time of day** (morning, midday, evening or any time) divides the list into parts, once a due habit has one. **Categories** filter it; upper and lower case make no difference, and each device remembers the choice until logout.
- Both belong to the person, not to the habit: members of a group habit arrange their own lists, and nobody else sees it.

### Stats on the detail page

Current streak, longest streak, total completed days, completion rate over the last 30 days. For weekly habits the rate is the share of the weekly goal that was reached; days or weeks still running only count once done.

### Statistics

Everything is computed from the entries, so it covers the time before 0.8 too. Only the person sees it.

- **Grid over all habits:** the shade is the share done of what counted that day. What was done always counts. A weekly habit expects no certain day, a break nothing. Today the open ones count as well, so the day fills up.
- **By weekday:** the share done per weekday in the last 12 months, for all habits and for each one, once there are 4 weeks of data. For a weekly habit it is how its done days are spread, for a habit to quit how the relapses are.
- Habits to quit are not part of sums over all habits, because days on which nothing happened would fill everything.
- **Milestones:** 7, 30, 100, 365 days and every further 365; for weekly habits 4, 12, 26, 52 weeks and every further 52. The habit page lists the day each was first reached. Checking off on the Today page says so once a day and device, again after a streak was lost and rebuilt. Several at once share one message. For a habit to quit the message comes when the Today page is opened on that day.
- **Year in review:** days with something done, how often a target was reached, the longest streak within the year, the most regular habit (at least 30 expected days and half of them done), the weekday and month with the most done, and the clean days of habits to quit. What does not stand out is left out.
- **Image to share:** drawn in the browser and shown before it leaves the device. Names of habits are only on it if switched on.

## Groups

- Habits are private by default.
- Any user can create a group and becomes its owner. The owner renames or deletes the group, removes members and manages group habits. An owner must transfer ownership (or delete the group) before leaving.
- Joining works through a link the owner can regenerate. Removing a member regenerates it too. No user search, nobody is added without agreeing.
- A group link never bypasses the registration mode.
- **Shared habits:** a user shares a personal habit with chosen groups, read-only, including its full history. Archiving hides it.
- **Group habits:** defined by the owner for everyone. Members opt in; only entries from their join day onward count. They appear on the member's normal dashboard.
- **Own targets:** every participant, the owner included, can have another target per day than the group, higher or lower, and other amounts to choose from. Nobody has to allow it. Schedule and unit are the same for everyone, and a habit to quit has no target.
  - An own target applies from the day of the change, like every target. The amounts have no history.
  - Each of the two stays when the owner changes the one of the group. Whoever enters the value of the group follows it again.
  - A new unit ends all own values from that day on, because nothing is converted. The dialog tells the owner before saving.
  - The group sees a target that differs, but not the amounts.
  - Joining asks for the target if there is something to count. For a simple checkmark it stays one click.
- Leaving, being removed, or deletion of the group or group habit: members keep their entries as a personal, archived habit, with their own targets and amounts.
- **Coming back:** whoever joins a group habit and still has that copy, or a personal habit of the same name, can take its history along. Everything moves into the group habit, the time in which the copy was archived becomes a break, and the copy is gone. The group then sees the earlier entries, and they count by the schedule of the group; the dialog says so if it differs. Past days keep their target unless the unit is another one, and from the day of joining the target of the group or the one chosen then applies.
- The owner can archive and restore a group habit for everyone.
- If an owner's account is deleted, the longest-standing member takes over; an empty group is deleted.

### Shared goals and challenges

The owner of a group sets them for one of its habits and a period of at most 366 days. Whoever takes part in the habit takes part in them.

- **Shared goal:** the sum of what everyone logged reaches a target, such as 100,000 steps in January. Not for habits to quit. Members see the sum, their own part and how many contributed, not the amounts of others.
- **Challenge:** everyone completes the habit on a number of days, such as 20 of 30. Each day counts by the target of the person, which can also be changed while the challenge runs. For habits to quit these are the clean days. Members see the days of each person.
- **No rankings:** people are listed in the order of the group, never by result.
- Those who join later count from their join day. Those who leave take their entries with them, so a sum can get smaller. Breaks do not change a target.
- They can start up to 31 days in the past. After the start only the name, the period and the target can change, after the end nothing. A group can have 20 that have not ended, and shows the latest 10 that have.
- While the habit is archived they stand still.
- They are part of the group, not of anyone's export, and are deleted with the habit.

## Accounts

- Username (case-insensitive) and password (min. 8 characters). No email.
- Login form issues a JWT in an HttpOnly, SameSite cookie, valid for 30 days unless configured otherwise. Login attempts are limited to 10 per username and client IP in 15 minutes. Logging out also ends the session on the server.
- Changing or resetting a password signs out all other sessions.
- **Passkeys** are an additional way to log in, without a username. Every account keeps its password as the way back in.
  - Users add up to 20 named passkeys in the settings after confirming their password, and can delete them. Fingerprint, face or PIN is always required.
  - They belong to the domain in the browser's address bar, taken from the `Origin` header, so there is nothing to configure.
  - Changing the password keeps them. A password reset link removes them, because it is also the way out when someone else took over the account.
  - The limit on login attempts does not apply to them.
- **Profile:** the username is required and can be changed. A picture and a description of up to 200 characters are optional. Members of a common group and admins can see them.
  - The browser crops pictures to 256 × 256 pixels and removes metadata such as the location. They are stored in SQLite.
- The first user becomes admin. After that registration is **Closed** by default. Modes: **Open**, **Closed**, **With invite**.
- Invite links are created by admins, work once, expire after 7 days and can be revoked. They do not work while registration is closed.
- **Guided start:** a new account sees three short steps, each of which can be skipped: profile, first habit (from a template or their own), group. Admins also learn how to invite others. Whoever came through a group link joins that group there and ends up in it. It appears once; accounts from before never see it.
- Admins can list users, create one-time password reset links, promote or demote admins and delete accounts. The last admin cannot be removed. The app never shows admins other users' habits.
- Users can change their password and delete their account.

## Your data

- **Export:** everyone can download their own data at any time: a JSON file with habits, schedules, archive times, breaks, entries and notes, a CSV file with one line per entry for spreadsheets, and a ZIP file with the own photos. What others wrote is not part of it.
- **Import** reads the JSON file. Before anything is saved it lists the habits in the file to choose from. Habits with a name that already exists are not selected at first, because an import only adds habits and never changes existing ones. Group habits become personal ones. Either everything chosen is imported or nothing. Photos are not imported. Breaks for all habits in the file are added too, unless one with the same start exists. A file can have up to 32 MB, which fits 200 habits logged daily for 26 years.
- The file has a format version. New kinds of data must be added to export and import, with a default for older files.
- **Automatic backups** of the whole database once a day into a folder, off until a folder is configured. The newest ones are kept, 7 by default. A backup is a normal database file: to restore it, stop the app and put it in place.
- **Devices:** the settings list where you are logged in, with browser, system, and when it was last used, to the hour. Each can be logged out, or all others at once, which also ends sessions that are not listed: those from before 0.5 only appear once they are used again. IP addresses are not stored.

## API for other programs

Described in [API.md](API.md): read the own habits and log, for Home Assistant, shortcuts and scripts.

- It lives under `/api/v1`, apart from the API of the app, and its format must stay compatible. API tokens work only there, and the login of the app does not. A leaked token therefore reaches no settings, groups or other people.
- Everyone can create up to 20 tokens after confirming their password, for reading or for reading and logging. A token is shown once and stored only as a hash.
- Changing the password and logging out all other devices keep tokens. A password reset link removes them, like passkeys.
- "Today" is the day where the person last used the app, because other programs often do not know it. It also ends at 4:00, or when the person ends it.

## Interface

- English and German, defaulting to the browser language.
- Light, dark and system theme. Language and theme are remembered per device.
- **Navigation** is the same everywhere: Today, Statistics, Feed, Groups and Notifications, plus the user menu with the settings, a switch for the dark theme and logging out. The archive is on the Today page.
- **Mobile:** bottom navigation, large check buttons and finger-sized controls, dialogs come up from the bottom, grids scroll sideways starting at today.
- **Settings** are a list of sections with the open one next to it, or on its own on small screens. Registration and users are a group there that only admins see.
- **Desktop:** sidebar with the running version, habit cards with the full year visible.
- Archiving happens at once and can be undone from the message that follows.
- Destructive actions always ask for confirmation. Taking back a reaction or a like does not: another tap restores it.
- Installable to the home screen.

## Reminders and offline (0.6)

This replaces the earlier decision against push notifications.

- **Reminders:** one optional time per habit and person, in the time zone of the device that was used last. The server sends a push notification then if the habit is due and still open that day. Habits with the same time share one notification. Reminders missed by more than an hour, for example while the server was off, are left out. One between midnight and 4:00 is about the day before and does not come once that day was ended.
- Push needs HTTPS and the permission of the browser, on an iPhone also the app on the home screen. It is switched on per device. The server creates its own keys and needs no account anywhere. The push services of the browser makers transport the notifications but cannot read them, and drop them after an hour. Notifications end with the session of the device. The key of the server is in the database and so in its backups.
- **Offline:** the app opens without a connection and shows what it loaded last. Checking off works for the habits on the Today page; everything else needs a connection. Changes are kept on the device and sent later. For each day the last change wins, by the time it was made; changes older than 30 days are refused. Logging out needs a connection and removes everything that was kept.
- **Fresh data:** whoever returns to the app sees the latest data without reloading the page. The feed only does so at the top, or the posts being read would move away.
- **Nudges:** group members can nudge someone whose shared habits are still open today, once a day per person. The other person sees it on the notifications page and as a push notification, if that is on. Everyone can turn nudges off; then nobody can send them any. The date of the sender counts, and only the latest nudge between two people is kept.

## Social features

Agreed on 2026-12-30, built one after the other: reactions, comments, photos, feed, hints about news.

- Everything attaches to an **entry** (user, habit, day). Whoever may see an entry sees everything attached to it and may react and comment, also across groups. There are no new permissions, and none for admins or group owners.
- **Reactions:** 👏 🔥 💪 ❤️ 😂, each at most once per person and entry. Reacting to your own entries is allowed.
- **Comments:** plain text up to 500 characters, no editing. The author and the owner of the entry can delete them. Everyone who sees one can like it and reply to it. Threads have one level: a reply to a reply joins the same thread and names who it answers. Deleting the first comment deletes its replies.
- **Photos:** one per entry, always optional, also on private habits. The browser shrinks them and removes metadata such as the location. They are stored in SQLite, so a backup stays a single file.
- **Feed:** entries with a photo from all your groups, newest upload first. It replaces following people: groups already are the circle of friends. Reactions and comments work right there: a double tap on the photo adds ❤️.
- **News:** a list on the notifications page of new reactions and comments on your entries, and of replies to and likes of your comments, and a dot in the navigation. Each leads to the post in the feed. An entry that is not in the feed, for example without a photo, is shown above it. Reactions and comments send no push notifications.
- Setting an entry back to 0 deletes what is attached to it, after a confirmation.
- When someone leaves a group, everything attached moves with their entries. What they left on entries of others stays until they delete their account.
- Archived habits accept nothing new, but things can be removed.
