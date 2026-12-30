package webpush

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"habit-tracker/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

func decode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The example of section 5 and appendix A of RFC 8291.
func TestEncryptionMatchesTheRFC(t *testing.T) {
	sender, err := ecdh.P256().NewPrivateKey(decode(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := encrypt([]byte("When I grow up, I want to be a watermelon"),
		decode(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV- JvLexhqUzORcx aOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"),
		decode(t, "BTBZMqHH6r4Tts7J_aSIgg"), sender, decode(t, "DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if s := base64.RawURLEncoding.EncodeToString(got); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}
}

func TestSending(t *testing.T) {
	status, requests := http.StatusCreated, 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.Header.Get("TTL") == "" || r.Header.Get("Content-Encoding") != "aes128gcm" || len(body) != 86+5+17 {
			t.Errorf("%s with %v and %d bytes", r.Method, r.Header, len(body))
		}
		token, key, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "vapid t="), ", k=")
		_, err := jwt.Parse(token, func(*jwt.Token) (any, error) {
			return ecdsa.ParseUncompressedPublicKey(elliptic.P256(), decode(t, key))
		}, jwt.WithValidMethods([]string{"ES256"}), jwt.WithAudience("https://"+r.Host), jwt.WithExpirationRequired())
		if err != nil {
			t.Error(err)
		}
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(status)
	}))
	defer server.Close()

	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sender, err := New(key.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Subscription{Endpoint: server.URL + "/secret", PublicKey: receiver.PublicKey().Bytes(), Auth: make([]byte, 16)}

	err = sender.Send(t.Context(), p, []byte("hello"))
	if err == nil || requests != 0 || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "no public address") {
		t.Fatalf("a local address got %d requests, error %v", requests, err)
	}

	transport := sender.client.Transport.(*http.Transport)
	transport.DialContext = nil
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig
	if err := sender.Send(t.Context(), p, []byte("hello")); err != nil {
		t.Error(err)
	}
	status = http.StatusGone
	if err := sender.Send(t.Context(), p, []byte("hello")); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("error %v for a subscription that has ended", err)
	}
	status, requests = http.StatusTemporaryRedirect, 0
	if err := sender.Send(t.Context(), p, []byte("hello")); err == nil || requests != 1 {
		t.Errorf("followed a redirect: %d requests, error %v", requests, err)
	}
	if sender.Send(t.Context(), p, make([]byte, 4000)) == nil {
		t.Error("sent more than push services take")
	}
}

func TestPublicAddresses(t *testing.T) {
	for address, want := range map[string]bool{
		"142.250.1.1": true, "2a00:1450:4001::1": true, "::ffff:142.250.1.1": true,
		"127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.17.0.1": false, "169.254.169.254": false,
		"100.100.1.1": false, "0.0.0.0": false, "0.1.2.3": false, "255.255.255.255": false, "224.0.0.1": false,
		"::1": false, "::": false, "::ffff:127.0.0.1": false, "::ffff:192.168.1.1": false, "::127.0.0.1": false,
		"fe80::1": false, "fd00::1": false, "ff02::1": false, "64:ff9b::7f00:1": false, "2002:7f00:1::": false,
	} {
		if got := isPublic(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: public %v, want %v", address, got, want)
		}
	}
}
