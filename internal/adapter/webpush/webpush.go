// Package webpush implements app.Push with VAPID (RFC 8292) and message encryption (RFC 8291).
package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

const (
	contact    = "https://github.com/bueckerlars/habit-tracker" // Apple requires one
	recordSize = 4096
	// Like for the server, a reminder more than an hour late is of no use.
	timeToLive = "3600"
)

type Sender struct {
	key    *ecdsa.PrivateKey
	public string
	client *http.Client
}

var _ app.Push = (*Sender)(nil)

// New takes the private key of the server as a P-256 scalar.
func New(key []byte) (*Sender, error) {
	private, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), key)
	if err != nil {
		return nil, err
	}
	public, err := private.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	return &Sender{private, base64.RawURLEncoding.EncodeToString(public), &http.Client{
		Timeout: 10 * time.Second,
		// No proxy from the environment: the check of the address would only see the proxy.
		Transport: &http.Transport{
			DialContext:            (&net.Dialer{Timeout: 5 * time.Second, Control: publicOnly}).DialContext,
			TLSHandshakeTimeout:    5 * time.Second,
			ForceAttemptHTTP2:      true,
			MaxResponseHeaderBytes: 16 << 10,
			MaxIdleConns:           20,
			IdleConnTimeout:        time.Minute,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (s *Sender) Key() string { return s.public }

func (s *Sender) Send(ctx context.Context, p domain.Subscription, payload []byte) error {
	endpoint, err := url.Parse(p.Endpoint)
	if err != nil {
		return errors.New("invalid endpoint") // it is a secret, so it must not get into the log
	}
	ephemeral, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt) // never fails
	body, err := encrypt(payload, p.PublicKey, p.Auth, ephemeral, salt)
	if err != nil {
		return err
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"aud": endpoint.Scheme + "://" + endpoint.Host,
		"exp": time.Now().Add(12 * time.Hour).Unix(),
		"sub": contact,
	}).SignedString(s.key)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid endpoint")
	}
	request.Header.Set("Authorization", "vapid t="+token+", k="+s.public)
	request.Header.Set("Content-Encoding", "aes128gcm")
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("TTL", timeToLive)
	request.Header.Set("Urgency", "high") // otherwise a sleeping phone gets it much later
	response, err := s.client.Do(request)
	if err != nil {
		if withURL := (*url.Error)(nil); errors.As(err, &withURL) {
			err = withURL.Err
		}
		return fmt.Errorf("%s: %w", endpoint.Host, err)
	}
	_ = response.Body.Close() // nothing in it matters
	switch {
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
		return domain.ErrNotFound
	case response.StatusCode/100 != 2:
		return fmt.Errorf("%s answered %d", endpoint.Host, response.StatusCode) // the text could be of any length
	}
	return nil
}

// encrypt returns a message with a single record, see section 3.4 of RFC 8291 and section 2 of RFC 8188.
func encrypt(plaintext, receiver, auth []byte, sender *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(plaintext) > recordSize-86-17 { // the header, the delimiter and the tag also have to fit
		return nil, errors.New("push message too long")
	}
	public, err := ecdh.P256().NewPublicKey(receiver)
	if err != nil {
		return nil, err
	}
	shared, err := sender.ECDH(public)
	if err != nil {
		return nil, err
	}
	own := sender.PublicKey().Bytes()
	secret, err := hkdf.Key(sha256.New, shared, auth, "WebPush: info\x00"+string(receiver)+string(own), 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := binary.BigEndian.AppendUint32(slices.Clone(salt), recordSize)
	out = append(out, byte(len(own)))
	out = append(out, own...)
	return gcm.Seal(out, nonce, append(slices.Clone(plaintext), 2), nil), nil // 2 marks the last record
}

// Networks that are not on the internet although netip has no name for them, or that lead to others.
var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // shared by customers of a provider, also Tailscale
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), // with Teredo
	netip.MustParsePrefix("2002::/16"), // 6to4
}

var globalIPv6 = netip.MustParsePrefix("2000::/3")

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && (ip.Is4() || globalIPv6.Contains(ip)) &&
		!slices.ContainsFunc(special, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// publicOnly runs right before connecting, when the name is resolved. Endpoints come from
// clients, who must not reach the network of the server through it.
func publicOnly(_, address string, _ syscall.RawConn) error {
	to, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(to.Addr()) {
		return errors.New("push service has no public address")
	}
	return nil
}
