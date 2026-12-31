// Package app contains the use cases. It talks to the outside world only
// through the ports in this file, which the adapters implement.
package app

import (
	"context"
	"time"

	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// Store runs a use case in one transaction.
type Store interface {
	// InTx commits only if work succeeds. These transactions run one at a time.
	InTx(ctx context.Context, work func(Tx) error) error
	// InReadTx shows work an unchanging state and rejects writes. It neither
	// waits for other transactions nor blocks them.
	InReadTx(ctx context.Context, work func(Tx) error) error
}

// Tx is the storage available inside a transaction. Methods that load a single
// thing return domain.ErrNotFound if it does not exist.
type Tx interface {
	Users
	Registration
	Habits
	Entries
	Groups
	Challenges
	Reminders
}

type Users interface {
	User(id int64) (domain.User, error)
	UserByName(name string) (domain.User, error) // ignores case
	AllUsers() ([]domain.User, error)
	AddUser(u domain.User) (id int64, err error)
	UpdateUser(u domain.User) error
	DeleteUser(id int64) error

	Avatar(userID int64) ([]byte, error)
	SaveAvatar(userID int64, image []byte) error
	DeleteAvatar(userID int64) error

	LastNudge(fromID, toID int64) (day string, err error)         // empty without one
	SaveNudge(fromID, toID int64, day string, at time.Time) error // replaces the one before

	// SaveReset replaces any earlier reset token of the user.
	SaveReset(userID int64, tokenHash string, expiresAt time.Time) error
	UserByReset(tokenHash string, now time.Time) (domain.User, error)
	DeleteReset(userID int64) error

	RevokeSession(id string, expiresAt time.Time) error // also takes it off the list and ends its push subscription
	SessionRevoked(id string) (bool, error)
	DeleteExpiredSessions(now time.Time) error
	// Listed sessions only inform their user. One that is missing can still be valid.
	SaveSession(s Session, now time.Time) error                                          // adds it or updates the last use
	SessionUsed(id string) (time.Time, error)                                            // long ago if it is not listed
	TrimSessions(userID int64, keep int) error                                           // drops those unused for longest from the list
	DeleteSessionsOf(userID int64) error                                                 // from the list, with all push subscriptions
	Devices(userID int64, currentSession string, now time.Time) ([]domain.Device, error) // current one first, then latest use

	PasskeysOf(userID int64) ([]domain.Passkey, error) // oldest first
	PasskeyByCredential(credentialID []byte) (domain.Passkey, error)
	AddPasskey(p domain.Passkey) error
	UpdatePasskey(p domain.Passkey) error
	DeletePasskey(id int64) error
	DeletePasskeysOf(userID int64) error

	APITokensOf(userID int64) ([]domain.APIToken, error) // oldest first
	APITokenByHash(hash string) (domain.APIToken, error)
	AddAPIToken(t domain.APIToken, hash string) error
	SetAPITokenUsed(id int64, at time.Time) error
	DeleteAPIToken(id int64) error
	DeleteAPITokensOf(userID int64) error
}

type Registration interface {
	RegistrationMode() (domain.RegistrationMode, error)
	SetRegistrationMode(mode domain.RegistrationMode) error
	Invites(now time.Time) ([]domain.Invite, error)
	AddInvite(tokenHash string, expiresAt time.Time) error
	InviteValid(tokenHash string, now time.Time) (bool, error)
	DeleteInviteByToken(tokenHash string) error
	DeleteInvite(id int64) error
	DeleteExpiredInvites(now time.Time) error
}

type Habits interface {
	Habit(id string) (domain.Habit, error)
	HabitsOf(userID int64, archived bool) ([]domain.Habit, error) // in the user's own order
	HabitsOfGroup(groupID int64) ([]domain.Habit, error)          // active ones first
	AddHabit(h domain.Habit) (id string, err error)
	UpdateHabit(h domain.Habit) error // without the rule
	DeleteHabit(id string) error
	DeletePersonalHabits(userID int64) error

	Rules(habitID string) ([]streak.Rule, error) // oldest first
	SetRules(habitID string, rules []streak.Rule) error
	Pauses(habitID string) ([]streak.Pause, error) // oldest first
	SavePause(habitID string, p streak.Pause) error

	Breaks(userID int64) ([]domain.Break, error) // latest first
	AddBreak(userID int64, b domain.Break) error
	UpdateBreak(b domain.Break) error
	DeleteBreak(id int64) error
	MoveBreaks(fromHabitID, toHabitID string, userID int64) error // only those for this one habit
	RemoveBreaks(habitID string, userID int64) error              // only those for this one habit

	Participant(habitID string, userID int64) (domain.Participant, error)
	Participants(habitID string) ([]domain.Participant, error)
	SaveParticipant(habitID string, p domain.Participant) error
	RemoveParticipant(habitID string, userID int64) error
	LastPosition(userID int64) (int, error)
	CountHabits(userID int64) (int, error) // archived ones included

	Entries(habitID string, userID int64) (map[string]int, error)                            // count per day
	EntriesBetween(habitID string, userID int64, from, until string) (map[string]int, error) // both days included
	FirstEntry(habitID string, userID int64) (day string, err error)                         // empty without one
	SetEntry(habitID string, userID int64, day string, count int) error                      // 0 removes it
	// Notes returns private texts per day. Only their author may get them.
	Notes(habitID string, userID int64) (map[string]string, error)
	SetNote(habitID string, userID int64, day, text string) error // an empty text removes it
	// AddEntries and AddNotes fill a new habit. They are much faster than adding single days.
	AddEntries(habitID string, userID int64, entries map[string]int) error
	AddNotes(habitID string, userID int64, notes map[string]string) error
	// MoveEntries keeps everything attached to the entries and takes the notes and change times along.
	MoveEntries(fromHabitID, toHabitID string, userID int64) error

	Shares(habitID string) (groupIDs []int64, err error)
	SetShares(habitID string, groupIDs []int64) error
	RemoveShares(groupID, userID int64) error
	// SharedHabits returns the active personal habits a user shares with a group.
	SharedHabits(groupID, userID int64) ([]domain.Habit, error)
}

// Entries covers single entries and what is attached to them.
type Entries interface {
	EntryCount(e domain.EntryID) (int, error)
	// EntryChanged tells when the count was last set, also to 0. Long ago if that is not known.
	EntryChanged(e domain.EntryID) (time.Time, error)
	SaveEntryChange(e domain.EntryID, at time.Time) error
	DeleteEntryChanges(before time.Time) error
	Reactions(e domain.EntryID) ([]domain.Reaction, error) // oldest first
	AddReaction(e domain.EntryID, userID int64, emoji string, at time.Time) error
	RemoveReaction(e domain.EntryID, userID int64, emoji string) error

	Comments(e domain.EntryID) ([]domain.Comment, error) // oldest first
	AddComment(e domain.EntryID, c domain.Comment) error
	DeleteComment(id int64) error                                     // with its replies
	CommentLikes(e domain.EntryID) (map[int64][]domain.Member, error) // by comment, oldest first
	LikeComment(id, userID int64, at time.Time) error
	UnlikeComment(id, userID int64) error

	Photo(e domain.EntryID) (domain.Photo, error) // without a version if there is none
	PhotoImage(e domain.EntryID) ([]byte, error)
	SavePhoto(p domain.Photo, image []byte, createdAt time.Time) error // replaces an earlier one
	DeletePhoto(e domain.EntryID) error
	PhotosOf(userID int64) ([]domain.Photo, error) // by day
	CountPhotos(userID int64) (int, error)
	// FeedPhotos returns photos of habits in a group of the user or shared with one, newest first.
	FeedPhotos(userID, beforeID int64, limit int) ([]domain.Photo, error)

	// News returns what others did with the entries and comments of a user, and nudges, newest first.
	// It includes entries that the user may no longer see.
	News(userID int64, limit int) ([]domain.News, error)
	NewsSeen(userID int64) (time.Time, error)
	SetNewsSeen(userID int64, at time.Time) error
}

type Groups interface {
	Group(id int64) (domain.Group, error)
	GroupByToken(joinToken string) (domain.Group, error)
	GroupsOf(userID int64) ([]domain.Group, error) // by name
	GroupsOwnedBy(userID int64) ([]domain.Group, error)
	AddGroup(g domain.Group) (id int64, err error)
	UpdateGroup(g domain.Group) error
	DeleteGroup(id int64) error

	Members(groupID int64) ([]domain.Member, error) // longest-standing first
	IsMember(groupID, userID int64) (bool, error)
	ShareGroup(userID, otherID int64) (bool, error)
	AddMember(groupID, userID int64) error // does nothing for members
	RemoveMember(groupID, userID int64) error
}

// Challenges covers shared goals and challenges of groups.
type Challenges interface {
	Challenge(groupID, id int64) (domain.Challenge, error)
	OpenChallenges(groupID int64, today string) ([]domain.Challenge, error)             // running ones first, then by first day
	EndedChallenges(groupID int64, today string, limit int) ([]domain.Challenge, error) // latest first
	AddChallenge(c domain.Challenge) error
	UpdateChallenge(c domain.Challenge) error
	DeleteChallenge(id int64) error
	// EntrySums adds up the entries of each participant between two days, both included. It leaves out those without any.
	EntrySums(habitID string, from, until string, target int) ([]domain.EntrySum, error)
}

// Reminders covers push notifications and what they are sent for.
type Reminders interface {
	// SaveSubscription replaces the earlier one of the session or with the same endpoint. It ends with the session.
	SaveSubscription(s Session, p domain.Subscription) error
	Subscriptions(userID int64, now time.Time) ([]domain.Subscription, error) // newest first
	DeleteSubscription(id int64) error
	DeleteSubscriptionOf(sessionID string) error

	SetTimeZone(userID int64, zone string) error
	Reminder(habitID string, userID int64) (at string, err error) // empty without one
	SaveReminder(r domain.Reminder, at, handledOn string) error
	MarkReminder(r domain.Reminder, day string) error // as handled on that day, unless its time was changed meanwhile
	MoveReminder(fromHabitID, toHabitID string, userID int64) error
	RemoveReminder(habitID string, userID int64) error
	ReminderZones() ([]string, error) // time zones of everyone with a reminder
	// DueReminders returns those between two times that were not handled on the day yet, in the order of
	// their user. It leaves out archived habits and users without a device to send to.
	DueReminders(zone, from, until, day string, now time.Time) ([]domain.Reminder, error)
}

// Push sends notifications through the push services of the browser makers.
type Push interface {
	Key() string // public, for browsers
	// Send encrypts the payload. It fails with domain.ErrNotFound if the subscription has ended.
	Send(ctx context.Context, s domain.Subscription, payload []byte) error
}

// Hasher protects passwords.
type Hasher interface {
	Hash(password string) (string, error)
	Matches(hash, password string) bool
}

// Releases knows the published versions of the app.
type Releases interface {
	Latest(ctx context.Context) (version string, err error) // such as v1.2.3
}

// Backups are copies of the whole database, named by their time to the minute.
type Backups interface {
	Times() ([]time.Time, error) // in any order
	// Add leaves nothing behind if it fails or ctx ends.
	Add(ctx context.Context, at time.Time) error
	Remove(at time.Time) error
}

// PasskeyVerifier runs the passkey protocol for the website at an origin. Both
// methods return options for the browser and a function that checks its answer,
// which fails with domain.ErrPasskey if the answer is not genuine.
type PasskeyVerifier interface {
	Register(origin string, u domain.User, existing []domain.Passkey) (options any, finish FinishRegistration, err error)
	Login(origin string) (options any, finish FinishLogin, err error)
}

// FinishRegistration returns the new passkey without its owner and name.
type FinishRegistration func(answer []byte) (domain.Passkey, error)

// FinishLogin returns the used passkey with its new state. It passes on errors of find.
type FinishLogin func(answer []byte, find func(credentialID []byte) (domain.Passkey, error)) (domain.Passkey, error)
