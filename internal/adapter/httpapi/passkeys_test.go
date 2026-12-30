package httpapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net/url"
	"testing"
)

// device is an authenticator with a single passkey.
type device struct {
	t      *testing.T
	origin string // the website it believes to be on
	flags  byte   // user present and verified
	count  uint32
	id     []byte
	owner  string
	key    *ecdsa.PrivateKey
}

func newDevice(t *testing.T) *device {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &device{t: t, origin: testOrigin, flags: 0b101, id: []byte(rand.Text())[:16], key: key}
}

var b64 = base64.RawURLEncoding.EncodeToString

func (d *device) clientData(kind string, options obj) []byte {
	return fmt.Appendf(nil, `{"type":%q,"challenge":%q,"origin":%q,"crossOrigin":false}`, kind, options["challenge"], d.origin)
}

func (d *device) authData(flags byte) []byte {
	u, _ := url.Parse(d.origin)
	site := sha256.Sum256([]byte(u.Hostname()))
	d.count++
	return binary.BigEndian.AppendUint32(append(site[:], flags), d.count)
}

func (d *device) credential(response obj) obj {
	return obj{"id": b64(d.id), "rawId": b64(d.id), "type": "public-key", "response": response, "clientExtensionResults": obj{}}
}

// create answers a registration with a new passkey.
func (d *device) create(options obj) obj {
	d.owner = options["user"].(obj)["id"].(string)
	public, err := d.key.PublicKey.Bytes() // 4, x, y
	if err != nil {
		d.t.Fatal(err)
	}
	auth := append(d.authData(d.flags|0x40), make([]byte, 16)...) // no model ID
	auth = append(append(auth, 0, byte(len(d.id))), d.id...)
	auth = append(append(auth, "\xa5\x01\x02\x03\x26\x20\x01\x21\x58\x20"...), public[1:33]...) // CBOR: ES256 key
	auth = append(append(auth, "\x22\x58\x20"...), public[33:]...)
	attestation := append([]byte("\xa3\x63fmt\x64none\x67attStmt\xa0\x68authData\x58"), byte(len(auth)))
	return d.credential(obj{
		"clientDataJSON":    b64(d.clientData("webauthn.create", options)),
		"attestationObject": b64(append(attestation, auth...)),
	})
}

// sign answers a login.
func (d *device) sign(options obj) obj {
	data, auth := d.clientData("webauthn.get", options), d.authData(d.flags)
	hash := sha256.Sum256(data)
	digest := sha256.Sum256(append(auth[:len(auth):len(auth)], hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, d.key, digest[:])
	if err != nil {
		d.t.Fatal(err)
	}
	return d.credential(obj{
		"clientDataJSON": b64(data), "authenticatorData": b64(auth), "signature": b64(signature), "userHandle": d.owner,
	})
}

func (c *client) addPasskey(d *device, name string) {
	c.t.Helper()
	r := c.call(200, "POST", "/me/passkeys", obj{"name": name, "password": "password1"})
	c.call(200, "POST", "/me/passkeys/"+r["id"].(string), d.create(r["options"].(obj)))
}

// passkeyLogin signs in with a fresh browser.
func (c *client) passkeyLogin(status int, d *device) *client {
	c.t.Helper()
	fresh := &client{t: c.t, h: c.h}
	r := fresh.call(200, "POST", "/login/passkey", nil)
	fresh.call(status, "POST", "/login/passkey/"+r["id"].(string), d.sign(r["options"].(obj)))
	return fresh
}

func TestPasskeyLogin(t *testing.T) {
	s := newServer(t)
	admin, adminID := s.signup("admin")
	d := newDevice(t)
	admin.addPasskey(d, " Phone ")
	if p := admin.call(200, "GET", "/me/passkeys", nil)["list"].([]any); len(p) != 1 || p[0].(obj)["name"] != "Phone" {
		t.Fatalf("passkeys: %v", p)
	}
	s.passkeyLogin(200, d).call(200, "GET", "/habits", nil)

	// a stranger can lock the password login, but not this one
	for range 10 {
		s.call(401, "POST", "/login", obj{"username": "admin", "password": "wrong"})
	}
	s.passkeyLogin(200, d)

	// a new password keeps passkeys, a reset link removes them
	admin.call(200, "PUT", "/me/password", obj{"current": "password1", "new": "password2"})
	s.passkeyLogin(200, d)
	token := admin.call(200, "POST", fmt.Sprintf("/admin/users/%d/reset", adminID), nil)["token"]
	admin.call(200, "POST", "/reset", obj{"token": token, "password": "password1"})
	s.passkeyLogin(400, d)
	if n := length(admin.call(200, "GET", "/me/passkeys", nil)["list"]); n != 0 {
		t.Errorf("%d passkeys after a reset", n)
	}
}

func TestPasskeyLoginRejectsForgeries(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	d := newDevice(t)
	admin.addPasskey(d, "Phone")

	for name, change := range map[string]func(*device){
		"other key":         func(d *device) { d.key = newDevice(t).key },
		"unknown passkey":   func(d *device) { d.id = newDevice(t).id },
		"other user":        func(d *device) { d.owner = b64([]byte("2")) },
		"phishing site":     func(d *device) { d.origin = "https://example.org" },
		"subdomain":         func(d *device) { d.origin = "https://evil.example.com" },
		"user not verified": func(d *device) { d.flags = 0b001 },
		"copied device":     func(d *device) { d.count = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			forged := *d
			change(&forged)
			s.passkeyLogin(400, &forged)
		})
	}

	// every answer works once
	r := s.call(200, "POST", "/login/passkey", nil)
	path, answer := "/login/passkey/"+r["id"].(string), d.sign(r["options"].(obj))
	fresh := &client{t: t, h: s.h}
	fresh.call(200, "POST", path, answer)
	fresh.call(400, "POST", path, answer)
	r = s.call(200, "POST", "/login/passkey", nil)
	s.call(400, "POST", "/login/passkey/"+r["id"].(string), answer)
	s.call(400, "POST", "/login/passkey/"+s.call(200, "POST", "/login/passkey", nil)["id"].(string), obj{})
}

func TestPasskeysBelongToTheirUser(t *testing.T) {
	s := newServer(t)
	admin, _ := s.signup("admin")
	admin.call(200, "PUT", "/admin/mode", obj{"mode": "open"})
	bob, _ := s.signup("bob")
	d := newDevice(t)

	s.call(401, "GET", "/me/passkeys", nil)
	admin.call(403, "POST", "/me/passkeys", obj{"name": "Phone", "password": "wrong"})
	admin.call(400, "POST", "/me/passkeys", obj{"name": " ", "password": "password1"})
	r := admin.call(200, "POST", "/me/passkeys", obj{"name": "Phone", "password": "password1"})
	bob.call(400, "POST", "/me/passkeys/"+r["id"].(string), d.create(r["options"].(obj)))

	// a password change in the meantime voids the confirmation
	r = admin.call(200, "POST", "/me/passkeys", obj{"name": "Phone", "password": "password1"})
	admin.call(200, "PUT", "/me/password", obj{"current": "password1", "new": "password2"})
	admin.call(401, "POST", "/me/passkeys/"+r["id"].(string), d.create(r["options"].(obj)))
	admin.call(200, "PUT", "/me/password", obj{"current": "password2", "new": "password1"})

	admin.addPasskey(d, "Phone")
	path := fmt.Sprintf("/me/passkeys/%d", id(admin.call(200, "GET", "/me/passkeys", nil)["list"].([]any)[0].(obj)))
	bob.call(404, "DELETE", path, nil)
	s.passkeyLogin(200, d)
	admin.call(200, "DELETE", path, nil)
	s.passkeyLogin(400, d)

	for i := range 20 {
		admin.addPasskey(newDevice(t), fmt.Sprint(i))
	}
	admin.call(409, "POST", "/me/passkeys", obj{"name": "One more", "password": "password1"})
}
