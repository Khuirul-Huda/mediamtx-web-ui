package httpapi

import (
	"net/http"
	"net/netip"
	"strings"
)

// forwardedForHeader carries the proxy chain of the original client address.
const forwardedForHeader = "X-Forwarded-For"

// clientIP returns the address a request is attributed to. Forwarded headers are
// believed only when the TCP peer is a trusted proxy.
func (s *Server) clientIP(r *http.Request) netip.Addr {
	peer := peerAddress(r.RemoteAddr)
	if !containsAddr(s.cfg.TrustedProxies, peer) {
		return peer
	}
	return s.forwardedClient(peer, r.Header.Values(forwardedForHeader))
}

// forwardedClient walks the X-Forwarded-For chain from the right and returns the first hop
// that is not a trusted proxy. An unparseable hop yields the zero address; a chain with no
// untrusted hop leaves the peer itself as the client.
func (s *Server) forwardedClient(peer netip.Addr, headers []string) netip.Addr {
	hops := forwardedHops(headers)
	for i := len(hops) - 1; i >= 0; i-- {
		hop, err := netip.ParseAddr(hops[i])
		if err != nil {
			return netip.Addr{}
		}
		hop = hop.Unmap()
		if !containsAddr(s.cfg.TrustedProxies, hop) {
			return hop
		}
	}
	return peer
}

// forwardedHops splits every X-Forwarded-For value on commas, keeping the order.
func forwardedHops(headers []string) []string {
	var hops []string
	for _, header := range headers {
		for _, part := range strings.Split(header, ",") {
			if hop := strings.TrimSpace(part); hop != "" {
				hops = append(hops, hop)
			}
		}
	}
	return hops
}

// peerAddress returns the address of a "host:port" or bare "host" remote address, unmapped from IPv4-in-IPv6.
// It returns the zero address when the text is not an address.
func peerAddress(remoteAddr string) netip.Addr {
	if ap, err := netip.ParseAddrPort(remoteAddr); err == nil {
		return ap.Addr().Unmap()
	}
	addr, err := netip.ParseAddr(remoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}

// containsAddr reports whether addr lies inside one of prefixes. The zero address is never inside.
func containsAddr(prefixes []netip.Prefix, addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}
