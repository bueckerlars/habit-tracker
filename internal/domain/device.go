package domain

// MaxDevices is how many devices are listed per user. Others stay logged in.
const MaxDevices = 100

// Device is where a user is logged in.
type Device struct {
	ID        int64
	SessionID string // secret enough to stay on the server
	UserAgent string
	LastUsed  int64 // Unix time, up to an hour behind
	ExpiresAt int64 // Unix time
}
