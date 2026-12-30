package app

// Message is what a push notification is about. The service worker puts it into words.
type Message struct {
	Kind  string   `json:"kind"`  // "reminder" or "nudge"
	Names []string `json:"names"` // of the habits, or of the person who nudges
	Path  string   `json:"path"`  // what a tap opens
}

// notify sends a push notification to all devices of a user without waiting for it.
// Call it after the transaction.
func (a *App) notify(userID int64, m Message) {}
