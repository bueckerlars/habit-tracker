package httpapi

import (
	"net/http"
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("10.0.0.1/32")}
	for name, tt := range map[string]struct {
		peer      string
		forwarded []string
		want      string
	}{
		"direct":                        {"203.0.113.5:1234", nil, "203.0.113.5"},
		"a stranger's header is a lie":  {"203.0.113.5:1234", []string{"1.1.1.1"}, "203.0.113.5"},
		"through a proxy":               {"172.17.0.1:1234", []string{"203.0.113.5"}, "203.0.113.5"},
		"forged part before the proxy":  {"172.17.0.1:1234", []string{"1.1.1.1, 203.0.113.5"}, "203.0.113.5"},
		"several headers":               {"172.17.0.1:1234", []string{"1.1.1.1", "203.0.113.5"}, "203.0.113.5"},
		"two proxies":                   {"172.17.0.1:1234", []string{"203.0.113.5, 10.0.0.1"}, "203.0.113.5"},
		"proxy without the header":      {"172.17.0.1:1234", nil, "172.17.0.1"},
		"garbage":                       {"172.17.0.1:1234", []string{"unknown"}, "172.17.0.1"},
		"IPv4 written as IPv6":          {"[::ffff:172.17.0.1]:1234", []string{"::ffff:203.0.113.5"}, "203.0.113.5"},
		"IPv6 counts the whole network": {"[2001:db8:1:2:3:4:5:6]:1234", nil, "2001:db8:1:2::/64"},
	} {
		t.Run(name, func(t *testing.T) {
			r := &http.Request{RemoteAddr: tt.peer, Header: http.Header{"X-Forwarded-For": tt.forwarded}}
			if got := clientIP(r, trusted); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
