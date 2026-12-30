// Package webauthn implements app.PasskeyVerifier.
package webauthn

import (
	"encoding/json"
	"log/slog"
	"net/url"
	"strconv"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type Verifier struct{}

var _ app.PasskeyVerifier = Verifier{}

// site returns the protocol for one origin. Taking the origin from the request
// is safe: the browser signs the domain it is on, and passkeys of one domain
// do not work on another.
func site(origin string) (*webauthn.WebAuthn, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		return nil, domain.ErrInvalid
	}
	w, err := webauthn.New(&webauthn.Config{
		RPID: u.Hostname(), RPDisplayName: "Habit Tracker", RPOrigins: []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired, // login works without a username
			UserVerification: protocol.VerificationRequired,
		},
	})
	if err != nil {
		slog.Debug("origin cannot use passkeys", "origin", origin, "error", err)
		return nil, domain.ErrInvalid
	}
	return w, nil
}

func rejected(err error) error {
	slog.Debug("passkey rejected", "error", err)
	return domain.ErrPasskey
}

func (Verifier) Register(origin string, u domain.User, existing []domain.Passkey) (any, app.FinishRegistration, error) {
	w, err := site(origin)
	if err != nil {
		return nil, nil, err
	}
	owner := user{id: u.ID, name: u.Username}
	known := make([]protocol.CredentialDescriptor, len(existing))
	for i, p := range existing {
		known[i] = protocol.CredentialDescriptor{Type: protocol.PublicKeyCredentialType, CredentialID: p.CredentialID}
	}
	options, session, err := w.BeginRegistration(owner, webauthn.WithExclusions(known))
	if err != nil {
		return nil, nil, err
	}
	return options.Response, func(answer []byte) (domain.Passkey, error) {
		parsed, err := protocol.ParseCredentialCreationResponseBytes(answer)
		if err != nil {
			return domain.Passkey{}, rejected(err)
		}
		credential, err := w.CreateCredential(owner, *session, parsed)
		if err != nil {
			return domain.Passkey{}, rejected(err)
		}
		data, err := json.Marshal(credential)
		return domain.Passkey{CredentialID: credential.ID, Credential: data}, err
	}, nil
}

func (Verifier) Login(origin string) (any, app.FinishLogin, error) {
	w, err := site(origin)
	if err != nil {
		return nil, nil, err
	}
	options, session, err := w.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, nil, err
	}
	return options.Response, func(answer []byte, find func([]byte) (domain.Passkey, error)) (p domain.Passkey, err error) {
		parsed, err := protocol.ParseCredentialRequestResponseBytes(answer)
		if err != nil {
			return p, rejected(err)
		}
		if p, err = find(parsed.RawID); err != nil {
			return
		}
		var stored webauthn.Credential
		if err = json.Unmarshal(p.Credential, &stored); err != nil {
			return
		}
		owner := user{id: p.UserID, credentials: []webauthn.Credential{stored}}
		_, updated, err := w.ValidatePasskeyLogin(func(_, _ []byte) (webauthn.User, error) { return owner, nil }, *session, parsed)
		if err != nil {
			return p, rejected(err)
		}
		if updated.Authenticator.CloneWarning {
			slog.Warn("passkey rejected, it may have been copied", "passkey", p.ID)
			return p, domain.ErrPasskey
		}
		p.Credential, err = json.Marshal(updated)
		return
	}, nil
}

// user shows a user to the library. The ID is what the device stores with the passkey.
type user struct {
	id          int64
	name        string
	credentials []webauthn.Credential
}

func (u user) WebAuthnID() []byte                         { return []byte(strconv.FormatInt(u.id, 10)) }
func (u user) WebAuthnName() string                       { return u.name }
func (u user) WebAuthnDisplayName() string                { return u.name }
func (u user) WebAuthnCredentials() []webauthn.Credential { return u.credentials }
