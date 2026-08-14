package httpapi

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// The forwarding header the web app sets. Standard, and the one any load
// balancer in front of this service will also set.
const forwardedForHeader = "X-Forwarded-For"

type clientIPKeyType struct{}

var clientIPKey clientIPKeyType

// resolveClientIP records the caller's address for the rate limiter.
//
// It deliberately replaces chi's middleware.RealIP, which rewrites RemoteAddr
// from X-Forwarded-For for *any* peer with no trusted-proxy list. That makes the
// per-IP limit a header away from useless: an attacker increments a forged
// address per request and every OTP request lands in a fresh bucket.
//
// Here the header is honoured only when the immediate peer is in
// TRUSTED_PROXIES, which is empty by default. An untrusted peer is limited by
// the address it actually connected from, which is the only thing it cannot lie
// about.
func (s *Server) resolveClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer := peerAddr(r)
		client := peer

		if s.trusts(peer) {
			// Leftmost entry: each proxy appends, so the first is the address the
			// trusted hop saw the browser connect from.
			if forwarded := firstForwardedAddr(r.Header.Get(forwardedForHeader)); forwarded.IsValid() {
				client = forwarded
			}
		}

		ctx := context.WithValue(r.Context(), clientIPKey, client.String())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) trusts(peer netip.Addr) bool {
	if !peer.IsValid() {
		return false
	}
	for _, network := range s.cfg.TrustedProxies {
		if network.Contains(peer) {
			return true
		}
	}
	return false
}

func peerAddr(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	// Unmap so that an IPv4 client arriving over a dual-stack listener as
	// ::ffff:1.2.3.4 shares a bucket with the same client over IPv4.
	return addr.Unmap()
}

func firstForwardedAddr(header string) netip.Addr {
	first, _, _ := strings.Cut(header, ",")
	addr, err := netip.ParseAddr(strings.TrimSpace(first))
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}

// clientIP returns the address recorded by resolveClientIP.
func clientIP(r *http.Request) string {
	ip, _ := r.Context().Value(clientIPKey).(string)
	return ip
}
