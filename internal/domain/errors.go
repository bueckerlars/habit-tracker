// Package domain holds the entities and rules of the app. It knows nothing
// about storage, HTTP or any other technology.
package domain

// Kind is the category of an error.
type Kind int

const (
	KindInvalid Kind = iota
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindTooManyRequests
	KindUnavailable
)

// Error is a failure the user can do something about. The frontend translates its code.
type Error struct {
	Kind Kind
	Code string
}

func (e Error) Error() string { return e.Code }

var (
	ErrNotFound      = Error{KindNotFound, "not_found"}
	ErrForbidden     = Error{KindForbidden, "forbidden"}
	ErrInvalid       = Error{KindInvalid, "invalid_input"}
	ErrBadLink       = Error{KindInvalid, "invalid_link"}
	ErrLoginRequired = Error{KindUnauthenticated, "login_required"}
	ErrBusy          = Error{KindUnavailable, "server_busy"}
	ErrWrongClock    = Error{KindInvalid, "wrong_clock"}

	ErrLogin              = Error{KindUnauthenticated, "wrong_credentials"}
	ErrPassword           = Error{KindForbidden, "wrong_password"}
	ErrTooManyAttempts    = Error{KindTooManyRequests, "too_many_attempts"}
	ErrRegistrationClosed = Error{KindForbidden, "registration_closed"}
	ErrInvalidUsername    = Error{KindInvalid, "invalid_username"}
	ErrUsernameTaken      = Error{KindConflict, "username_taken"}
	ErrInvalidImage       = Error{KindInvalid, "invalid_image"}
	ErrPasswordLength     = Error{KindInvalid, "password_length"}
	ErrLastAdmin          = Error{KindConflict, "last_admin"}
	ErrPasskey            = Error{KindInvalid, "passkey_failed"}
	ErrTooManyPasskeys    = Error{KindConflict, "too_many_passkeys"}
	ErrTooManyAPITokens   = Error{KindConflict, "too_many_tokens"}
	ErrInvalidToken       = Error{KindUnauthenticated, "invalid_token"}
	ErrReadOnlyToken      = Error{KindForbidden, "read_only_token"}

	ErrPush = Error{KindUnavailable, "push_failed"}

	ErrTooManyHabits     = Error{KindConflict, "too_many_habits"}
	ErrTooManyBreaks     = Error{KindConflict, "too_many_breaks"}
	ErrTooManyChallenges = Error{KindConflict, "too_many_challenges"}
	ErrArchiveFirst      = Error{KindConflict, "archive_first"}
	ErrBeforeJoining     = Error{KindInvalid, "before_joining"}
	ErrChangeTooOld      = Error{KindInvalid, "change_too_old"}
	ErrEntryInUse        = Error{KindConflict, "entry_in_use"}
	ErrTooManyComments   = Error{KindConflict, "too_many_comments"}
	ErrTooManyPhotos     = Error{KindConflict, "too_many_photos"}
	ErrOwnerCannotLeave  = Error{KindConflict, "owner_cannot_leave"}
	ErrUnitChanged       = Error{KindConflict, "unit_changed"}
	ErrCannotNudge       = Error{KindConflict, "cannot_nudge"}

	ErrInvalidFile  = Error{KindInvalid, "invalid_file"}
	ErrNewerFile    = Error{KindInvalid, "newer_file"}
	ErrFileTooLarge = Error{KindInvalid, "file_too_large"}
)
