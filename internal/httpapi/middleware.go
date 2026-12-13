package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	// sessionCookieName is the browser session cookie. The __Host- prefix pins it to this origin.
	sessionCookieName = "__Host-mtxui_session"
	// csrfHeader must accompany every unsafe API request; a plain form post cannot set it.
	csrfHeader = "X-MTXUI"
	// hstsValue is sent only when the listener serves HTTPS.
	hstsValue = "max-age=63072000; includeSubDomains"
	// contentSecurityPolicy keeps the UI to its own origin.
	contentSecurityPolicy = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; " +
		"img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; font-src 'self'; " +
		"worker-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"
)

// securityHeaders is sent on every response.
var securityHeaders = [...]struct{ name, value string }{
	{"Content-Security-Policy", contentSecurityPolicy},
	{"X-Content-Type-Options", "nosniff"},
	{"Referrer-Policy", "no-referrer"},
	{"Cross-Origin-Opener-Policy", "same-origin"},
	{"Cross-Origin-Resource-Policy", "same-origin"},
	{"Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), interest-cohort=()"},
	{"X-Frame-Options", "DENY"},
}

// sessionKey is the context key of the session a request signed in with.
type sessionKey struct{}

// withSession returns a copy of ctx that carries the session.
func withSession(ctx context.Context, sess store.Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, sess)
}

// sessionFrom returns the session the request signed in with, if any.
func sessionFrom(ctx context.Context) (store.Session, bool) {
	sess, ok := ctx.Value(sessionKey{}).(store.Session)
	return sess, ok
}

// principalOf returns the request's principal, or the zero principal when it has none.
// Routes that need a principal are behind requireRole, which guarantees one.
func principalOf(r *http.Request) auth.Principal {
	p, _ := principalFrom(r.Context())
	return p
}

// localAdminPrincipal is the identity every request has when sign-in is off.
func localAdminPrincipal() auth.Principal {
	return auth.Principal{UserID: 0, Name: "local", Role: store.RoleAdmin}
}

// api wraps an API handler: no-store caching, the same-origin check for unsafe methods, and the principal.
func (s *Server) api(h http.HandlerFunc) http.Handler {
	crossOrigin := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if isUnsafeMethod(r.Method) && !isSameOriginWrite(crossOrigin, r) {
			writeError(w, http.StatusForbidden, "cross-origin request refused")
			return
		}
		h(w, s.identify(r))
	})
}

// isUnsafeMethod reports whether the method can change state.
func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		return true
	}
	return false
}

// isSameOriginWrite reports whether r carries the CSRF header and comes from the same origin.
func isSameOriginWrite(crossOrigin *http.CrossOriginProtection, r *http.Request) bool {
	if r.Header.Get(csrfHeader) != "1" {
		return false
	}
	return crossOrigin.Check(r) == nil
}

// identify attaches the signed-in principal and its session to r. With sign-in off, every request is the local admin.
// An invalid session leaves the request anonymous; a failed session lookup is logged and also leaves it anonymous.
func (s *Server) identify(r *http.Request) *http.Request {
	if s.cfg.Mode == AuthDisabled {
		return r.WithContext(withPrincipal(r.Context(), localAdminPrincipal()))
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return r
	}
	p, sess, err := s.cfg.Auth.Authenticate(r.Context(), cookie.Value)
	if err != nil {
		if !errors.Is(err, auth.ErrSessionInvalid) {
			logf("session lookup failed: %v", err)
		}
		return r
	}
	return r.WithContext(withSession(withPrincipal(r.Context(), p), sess))
}

// requireRole answers 401 when no one is signed in and 403 when the signed-in role is below role.
func (s *Server) requireRole(role store.Role, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := principalFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "sign in required")
			return
		}
		if !auth.Allows(p.Role, role) {
			writeError(w, http.StatusForbidden, "your role cannot do this")
			return
		}
		h(w, r)
	}
}

// rateLimited applies the per-client-address limit to h and answers 429 with Retry-After when it is exceeded.
func (s *Server) rateLimited(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allowed, wait := s.limiter.allow(s.clientIP(r))
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(wait)))
			writeError(w, http.StatusTooManyRequests, "too many attempts, wait before trying again")
			return
		}
		h(w, r)
	}
}

// retryAfterSeconds rounds a wait up to whole seconds, never below one.
func retryAfterSeconds(wait time.Duration) int {
	return max(1, int((wait+time.Second-1)/time.Second))
}

// callbackOnly serves MediaMTX's auth callback. MediaMTX sends it, so there is no CSRF check.
// It answers only to TCP peers in AuthCallbackFrom, or to loopback when that list is empty.
func (s *Server) callbackOnly(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !s.fromCallbackNetwork(peerAddress(r.RemoteAddr)) {
			writeError(w, http.StatusForbidden, "callback refused from this address")
			return
		}
		h(w, r)
	})
}

// fromCallbackNetwork reports whether peer may call the MediaMTX auth callback.
func (s *Server) fromCallbackNetwork(peer netip.Addr) bool {
	if len(s.cfg.AuthCallbackFrom) == 0 {
		return peer.IsLoopback()
	}
	return containsAddr(s.cfg.AuthCallbackFrom, peer)
}

// withSecurityHeaders adds the browser security headers to every response.
func (s *Server) withSecurityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, header := range securityHeaders {
			w.Header().Set(header.name, header.value)
		}
		if s.cfg.TLS {
			w.Header().Set("Strict-Transport-Security", hstsValue)
		}
		h.ServeHTTP(w, r)
	})
}

// handleNotFound answers unknown API paths with a JSON 404.
func (s *Server) handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

// setSessionCookie stores the session token in the session cookie, valid until expires.
func setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	cookie := sessionCookie(token)
	cookie.Expires = expires
	http.SetCookie(w, cookie)
}

// clearSessionCookie expires the session cookie at once.
func clearSessionCookie(w http.ResponseWriter) {
	cookie := sessionCookie("")
	cookie.MaxAge = -1 // net/http writes this as Max-Age=0
	http.SetCookie(w, cookie)
}

// sessionCookie returns the session cookie with its fixed attributes.
func sessionCookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}
