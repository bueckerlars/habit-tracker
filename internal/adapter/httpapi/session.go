package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"habit-tracker/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

const cookieName = "session"

type SessionConfig struct {
	Lifetime     time.Duration
	SecureCookie SecureCookie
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
	mode := c.session.SecureCookie
	http.SetCookie(c.w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   mode == SecureAlways || mode == SecureAuto && https,
	})
}

func (c *request) startSession(u domain.User) error {
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{u.TokenVersion, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(u.ID, 10),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(c.session.Lifetime)),
	}}).SignedString(c.secret)
	if err == nil {
		c.setCookie(token, int(c.session.Lifetime.Seconds()))
	}
	return err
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
	if err != nil {
		return nil //nolint:nilerr // an invalid token means not signed in
	}
	id, _ := strconv.ParseInt(cl.Subject, 10, 64) // 0 never exists
	u, err := c.app.Authenticate(c.r.Context(), id, cl.Version)
	if errors.Is(err, domain.ErrLoginRequired) {
		return nil
	}
	c.user, c.actor.UserID = u, u.ID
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
