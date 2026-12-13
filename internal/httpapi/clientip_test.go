package httpapi

import (
	"net/netip"
	"testing"
)

func TestClientIPUsesPeerAddressWhenNoProxyIsTrusted(t *testing.T) {
	env := newTestServer(t)
	r := getRequest("/")
	r.RemoteAddr = "198.51.100.4:50000"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")

	got := env.server.clientIP(r)

	if got != netip.MustParseAddr("198.51.100.4") {
		t.Fatalf("clientIP = %s, want the peer 198.51.100.4 because no proxy is trusted", got)
	}
}

func TestClientIPReadsForwardedForOnlyFromTrustedPeers(t *testing.T) {
	trusted := netip.MustParsePrefix("10.0.0.0/8")
	cases := []struct {
		name       string
		remoteAddr string
		xff        []string
		want       string
	}{
		{"untrusted peer ignores X-Forwarded-For", "198.51.100.4:1", []string{"203.0.113.9"}, "198.51.100.4"},
		{"trusted peer without header is itself", "10.1.2.3:1", nil, "10.1.2.3"},
		{"trusted peer yields the right-most untrusted hop", "10.1.2.3:1", []string{"203.0.113.9, 10.9.9.9"}, "203.0.113.9"},
		{"several X-Forwarded-For headers are one chain", "10.1.2.3:1", []string{"203.0.113.9", "10.9.9.9"}, "203.0.113.9"},
		{"unparseable hop gives the invalid address", "10.1.2.3:1", []string{"not-an-ip"}, ""},
		{"IPv4-mapped IPv6 peer is matched as IPv4", "[::ffff:10.1.2.3]:1", []string{"203.0.113.9"}, "203.0.113.9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t, withTrustedProxies(trusted))
			r := getRequest("/")
			r.RemoteAddr = tc.remoteAddr
			for _, value := range tc.xff {
				r.Header.Add("X-Forwarded-For", value)
			}

			got := env.server.clientIP(r)

			if tc.want == "" {
				if got.IsValid() {
					t.Fatalf("clientIP = %s, want the zero address", got)
				}
				return
			}
			if got.String() != tc.want {
				t.Fatalf("clientIP = %s, want %s", got, tc.want)
			}
		})
	}
}
