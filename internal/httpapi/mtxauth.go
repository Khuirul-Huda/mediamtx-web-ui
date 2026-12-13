package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	// maxMTXAuthBody caps the callback body.
	maxMTXAuthBody = 16 << 10
	// denialWindow is how often a refusal per user and address is written to the audit log.
	denialWindow = time.Minute
	// maxDenialEntries bounds the throttle memory.
	maxDenialEntries = 4096
	// denialAuditAction names refused MediaMTX requests in the audit log.
	denialAuditAction = "stream.denied"
	// mtxDeniedMessage is the answer to a refused MediaMTX request; MediaMTX does not show it.
	mtxDeniedMessage = "access denied"
)

// mediaMTXAuthBody is the part of MediaMTX's auth callback that mtx-ui decides on.
// Other fields MediaMTX sends are ignored, because MediaMTX adds fields over time.
type mediaMTXAuthBody struct {
	User     string `json:"user"`
	Password string `json:"password"`
	Token    string `json:"token"`
	Action   string `json:"action"`
	Path     string `json:"path"`
	Protocol string `json:"protocol"`
}

// denialDetail is the audit detail of a refused MediaMTX request. It never holds a password or token.
type denialDetail struct {
	Action   string `json:"action"`
	Protocol string `json:"protocol"`
	User     string `json:"user"`
}

// denialKey identifies one refusal stream for throttling.
type denialKey struct {
	user string
	ip   netip.Addr
}

// denialThrottle remembers when a refusal was last audited. The zero value is ready to use.
type denialThrottle struct {
	mu   sync.Mutex
	last map[denialKey]time.Time
}

// allow reports whether a refusal for key should be audited at now, and records it when so.
func (d *denialThrottle) allow(key denialKey, now time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.last == nil {
		d.last = make(map[denialKey]time.Time)
	}
	if prev, seen := d.last[key]; seen && now.Sub(prev) < denialWindow {
		return false
	}
	if len(d.last) >= maxDenialEntries {
		d.forgetExpired(now)
	}
	d.last[key] = now
	return true
}

// forgetExpired drops entries older than the window. If that frees nothing, it resets the map so the bound holds.
func (d *denialThrottle) forgetExpired(now time.Time) {
	for key, at := range d.last {
		if now.Sub(at) >= denialWindow {
			delete(d.last, key)
		}
	}
	if len(d.last) >= maxDenialEntries {
		clear(d.last)
	}
}

// handleMediaMTXAuth decides whether MediaMTX may serve one request (the decision table in docs/API.md).
func (s *Server) handleMediaMTXAuth(w http.ResponseWriter, r *http.Request) {
	var body mediaMTXAuthBody
	if !decodeMTXAuth(w, r, &body) {
		return
	}
	if s.mtxAllowed(r.Context(), body) {
		w.WriteHeader(http.StatusOK)
		return
	}
	s.denyMTX(w, r, body)
}

// decodeMTXAuth reads the callback body leniently. A body that is not JSON answers 400.
func decodeMTXAuth(w http.ResponseWriter, r *http.Request, body *mediaMTXAuthBody) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxMTXAuthBody)
	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// mtxAllowed reports whether body is the service login or a stream token that grants the action.
func (s *Server) mtxAllowed(ctx context.Context, body mediaMTXAuthBody) bool {
	return s.isServiceLogin(body) || s.streamTokenGrants(ctx, body.Password, body) || s.streamTokenGrants(ctx, body.Token, body)
}

// isServiceLogin reports whether body carries the credentials mtx-ui uses towards MediaMTX.
// Those allow every action. An unconfigured service login never matches, even an empty one.
func (s *Server) isServiceLogin(body mediaMTXAuthBody) bool {
	creds := s.cfg.ServiceCredentials
	if creds.User == "" || creds.Pass == "" {
		return false
	}
	userMatches := subtle.ConstantTimeCompare([]byte(body.User), []byte(creds.User)) == 1
	passMatches := subtle.ConstantTimeCompare([]byte(body.Password), []byte(creds.Pass)) == 1
	return userMatches && passMatches
}

// streamTokenGrants reports whether candidate is an enabled stream token whose owner matches the requested user
// and whose role may perform the requested action.
func (s *Server) streamTokenGrants(ctx context.Context, candidate string, body mediaMTXAuthBody) bool {
	if candidate == "" {
		return false
	}
	owner, err := s.cfg.Auth.StreamTokenUser(ctx, candidate)
	if err != nil {
		if !errors.Is(err, auth.ErrBadToken) {
			logf("stream token lookup failed: %v", err)
		}
		return false
	}
	if body.User != "" && owner.Name != body.User {
		return false
	}
	return mtxActionAllowed(owner.Role, body.Action)
}

// mtxActionAllowed is the stream-token rule: read and playback for every role, publish for operators and admins.
// API, metrics, pprof and unknown actions are never granted to a stream token.
func mtxActionAllowed(role store.Role, action string) bool {
	switch action {
	case "read", "playback":
		return true
	case "publish":
		return auth.Allows(role, store.RoleOperator)
	}
	return false
}

// denyMTX answers 401 and audits the refusal at most once a minute per user and address.
func (s *Server) denyMTX(w http.ResponseWriter, r *http.Request, body mediaMTXAuthBody) {
	writeError(w, http.StatusUnauthorized, mtxDeniedMessage)
	key := denialKey{user: body.User, ip: s.clientIP(r)}
	if !s.denials.allow(key, s.cfg.Clock.Now()) {
		return
	}
	detail := denialDetail{Action: body.Action, Protocol: body.Protocol, User: body.User}
	s.audit(r, auditEvent{Action: denialAuditAction, Target: body.Path, Outcome: "denied", Detail: detail})
}
