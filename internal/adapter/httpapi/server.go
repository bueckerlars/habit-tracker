// Package httpapi exposes the use cases as a JSON API. It translates between
// HTTP and the core and holds no rules of its own.
package httpapi

import (
	"net/http"

	"habit-tracker/internal/app"
)

type Server struct {
	app     *app.App
	updates *app.Updates
	secret  []byte // signs session tokens
	config  Config
}

// New returns the complete web app. Everything outside /api/ goes to frontend.
func New(a *app.App, updates *app.Updates, secret []byte, config Config, frontend http.Handler) http.Handler {
	s := &Server{a, updates, secret, config}
	mux := http.NewServeMux()
	public := func(pattern string, h handler) { mux.HandleFunc(pattern, s.serve(withSession(h), maxBody)) }
	authed := func(pattern string, h handler) { public(pattern, requireUser(h)) }

	public("GET /api/status", getStatus)
	public("POST /api/register", register)
	public("POST /api/login", login)
	public("POST /api/login/passkey", startPasskeyLogin)
	public("POST /api/login/passkey/{request}", finishPasskeyLogin)
	public("POST /api/logout", logout)
	public("POST /api/reset", resetPassword)
	authed("GET /api/version", getVersion)
	authed("GET /api/users/{id}/avatar", getAvatar)
	authed("PUT /api/me/profile", updateProfile)
	authed("POST /api/me/welcomed", finishWelcome)
	authed("PUT /api/me/nudges", setNudges)
	authed("GET /api/me/day", waitForDay)
	authed("PUT /api/me/day", endDay)
	authed("DELETE /api/me/day", reopenDay)
	authed("PUT /api/me/avatar", setAvatar)
	authed("DELETE /api/me/avatar", removeAvatar)
	authed("PUT /api/me/password", changePassword)
	authed("DELETE /api/me", deleteMe)
	authed("GET /api/me/passkeys", listPasskeys)
	authed("POST /api/me/passkeys", startPasskeyRegistration)
	authed("POST /api/me/passkeys/{request}", finishPasskeyRegistration)
	authed("DELETE /api/me/passkeys/{id}", deletePasskey)
	authed("GET /api/me/tokens", listAPITokens)
	authed("POST /api/me/tokens", createAPIToken)
	authed("DELETE /api/me/tokens/{id}", revokeAPIToken)
	authed("GET /api/me/sessions", listDevices)
	authed("DELETE /api/me/sessions", logoutOthers)
	authed("DELETE /api/me/sessions/{id}", logoutDevice)

	authed("GET /api/me/push", getPushKey)
	authed("PUT /api/me/push", subscribe)
	authed("DELETE /api/me/push", unsubscribe)
	authed("POST /api/me/push/test", testPush)

	authed("GET /api/me/export/json", exportJSON)
	authed("GET /api/me/export/csv", exportCSV)
	authed("GET /api/me/export/photos", exportPhotos)
	mux.HandleFunc("POST /api/me/import", s.serve(withSession(requireUser(importFile)), maxImportBody))

	// The core checks that the user is an admin.
	authed("GET /api/admin", getAdmin)
	authed("PUT /api/admin/mode", setMode)
	authed("POST /api/admin/invites", createInvite)
	authed("DELETE /api/admin/invites/{id}", deleteInvite)
	authed("POST /api/admin/users/{id}/reset", createReset)
	authed("PUT /api/admin/users/{id}/admin", setAdmin)
	authed("DELETE /api/admin/users/{id}", deleteUser)

	authed("GET /api/habits", listHabits)
	authed("POST /api/habits", createHabit)
	authed("PUT /api/habits/order", orderHabits)
	authed("GET /api/habits/{id}", getHabit)
	authed("PUT /api/habits/{id}", updateHabit)
	authed("DELETE /api/habits/{id}", deleteHabit)
	authed("POST /api/habits/{id}/archive", archiveHabit)
	authed("POST /api/habits/{id}/restore", restoreHabit)
	authed("PUT /api/habits/{id}/days/{day}", setDay)
	authed("PUT /api/habits/{id}/days/{day}/note", setNote)
	authed("GET /api/habits/{id}/entries/{user}/{day}", getEntry)
	authed("PUT /api/habits/{id}/entries/{user}/{day}/reactions", setReaction)
	authed("POST /api/habits/{id}/entries/{user}/{day}/comments", addComment)
	authed("DELETE /api/habits/{id}/entries/{user}/{day}/comments/{comment}", deleteComment)
	authed("PUT /api/habits/{id}/entries/{user}/{day}/comments/{comment}/like", likeComment)
	authed("GET /api/habits/{id}/entries/{user}/{day}/photo", getPhoto)
	mux.HandleFunc("PUT /api/habits/{id}/entries/{user}/{day}/photo", s.serve(withSession(requireUser(setPhoto)), maxPhotoBody))
	authed("DELETE /api/habits/{id}/entries/{user}/{day}/photo", removePhoto)
	authed("PUT /api/habits/{id}/shares", setShares)
	authed("PUT /api/habits/{id}/reminder", setReminder)
	authed("PUT /api/habits/{id}/place", setPlace)
	authed("PUT /api/habits/{id}/own", setOwn)
	authed("POST /api/habits/{id}/membership", joinHabit)
	authed("POST /api/habits/{id}/membership/{previous}", rejoinHabit)
	authed("DELETE /api/habits/{id}/membership", leaveHabit)

	authed("GET /api/review/{year}", getReview)

	authed("GET /api/breaks", listBreaks)
	authed("POST /api/breaks", addBreak)
	authed("POST /api/breaks/{id}/end", endBreak)
	authed("DELETE /api/breaks/{id}", deleteBreak)

	authed("GET /api/stats", getStats)
	authed("GET /api/feed", getFeed)
	authed("GET /api/news", hasNews)
	authed("POST /api/news/read", readNews)
	authed("GET /api/groups", listGroups)
	authed("POST /api/groups", createGroup)
	authed("GET /api/groups/{id}", getGroup)
	authed("PUT /api/groups/{id}", renameGroup)
	authed("DELETE /api/groups/{id}", deleteGroup)
	authed("POST /api/groups/{id}/token", renewJoinToken)
	authed("PUT /api/groups/{id}/owner", transferGroup)
	authed("POST /api/groups/{id}/habits", createGroupHabit)
	authed("POST /api/groups/{id}/challenges", createChallenge)
	authed("PUT /api/groups/{id}/challenges/{challenge}", updateChallenge)
	authed("DELETE /api/groups/{id}/challenges/{challenge}", deleteChallenge)
	authed("GET /api/groups/{id}/habits/{habit}/{user}", getMemberHabit)
	authed("DELETE /api/groups/{id}/members/{user}", removeMember)
	authed("POST /api/groups/{id}/members/{user}/nudge", nudge)
	authed("GET /api/join/{token}", previewJoin)
	authed("POST /api/join/{token}", joinGroup)

	// For other programs: an API token opens these and nothing else, a session opens everything but these.
	mux.HandleFunc("GET /api/v1/habits", s.serve(withToken(false, listHabitsV1), maxBody))
	mux.HandleFunc("GET /api/v1/habits/{id}", s.serve(withToken(false, getHabitV1), maxBody))
	mux.HandleFunc("POST /api/v1/habits/{id}/log", s.serve(withToken(true, logHabitV1), maxBody))
	mux.HandleFunc("PUT /api/v1/habits/{id}/days/{day}", s.serve(withToken(true, setDayV1), maxBody))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "not_found"})
	})
	mux.Handle("/", frontend)

	return secureHeaders(http.NewCrossOriginProtection().Handler(mux))
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
