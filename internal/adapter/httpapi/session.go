package httpapi

import (
	"crypto/rand"
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

const cookieName = "session"

type Config struct {
	SessionLifetime time.Duration
	SecureCookie    SecureCookie
	TrustedProxies  []netip.Prefix // whose X-Forwarded-For header counts
}

// SecureCookie decides whether browsers send the session cookie over HTTPS only.
type SecureCookie string

const (
	SecureAuto   SecureCookie = "auto" // for requests that came in through HTTPS
	SecureAlways SecureCookie = "always"
	SecureNever  SecureCookie = "never"
)

type claims struct {
	Version int `json:"ver"` // must match the user's TokenVersion
	jwt.RegisteredClaims
}

func (c *request) setCookie(value string, maxAge int) {
	https := c.r.TLS != nil || c.r.Header.Get("X-Forwarded-Proto") == "https"
	mode := c.config.SecureCookie
	http.SetCookie(c.w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   mode == SecureAlways || mode == SecureAuto && https,
	})
}

func (c *request) startSession(u domain.User) error {
	s := app.Session{
		ID: rand.Text(), UserID: u.ID, TokenVersion: u.TokenVersion,
		ExpiresAt: time.Now().Add(c.config.SessionLifetime), UserAgent: c.r.UserAgent(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{s.TokenVersion, jwt.RegisteredClaims{
		ID:        s.ID,
		Subject:   strconv.FormatInt(s.UserID, 10),
		ExpiresAt: jwt.NewNumericDate(s.ExpiresAt),
	}}).SignedString(c.secret)
	if err != nil {
		return err
	}
	if err := c.app.SaveSession(c.r.Context(), s); err != nil {
		return err
	}
	c.setCookie(token, int(c.config.SessionLifetime.Seconds()))
	return nil
}

func (c *request) endSession() { c.setCookie("", -1) }

// authenticate fills in the user; without a valid session they stay empty.
func (c *request) authenticate() error {
	cookie, err := c.r.Cookie(cookieName)
	if err != nil {
		return nil //nolint:nilerr // no cookie means not signed in
	}
	var cl claims
	_, err = jwt.ParseWithClaims(cookie.Value, &cl, func(*jwt.Token) (any, error) { return c.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || cl.ID == "" {
		return nil //nolint:nilerr // an invalid token means not signed in
	}
	id, _ := strconv.ParseInt(cl.Subject, 10, 64) // 0 never exists
	session := app.Session{ID: cl.ID, UserID: id, TokenVersion: cl.Version, ExpiresAt: cl.ExpiresAt.Time, UserAgent: c.r.UserAgent(), TimeZone: c.r.Header.Get("X-Time-Zone")}
	u, err := c.app.Authenticate(c.r.Context(), session)
	if errors.Is(err, domain.ErrLoginRequired) {
		return nil
	}
	c.user, c.session, c.actor.UserID = u, session, u.ID
	return err
}

func requireUser(h handler) handler {
	return func(c *request) (any, error) {
		if c.actor.UserID == 0 {
			return nil, domain.ErrLoginRequired
		}
		return h(c)
	}
}
