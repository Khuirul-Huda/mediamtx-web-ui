package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// maxJSONBody caps every JSON request body.
const maxJSONBody = 64 << 10

type principalKey struct{}

// withPrincipal returns a copy of ctx that carries the signed-in principal.
func withPrincipal(ctx context.Context, p auth.Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// principalFrom returns the signed-in principal, if any.
func principalFrom(ctx context.Context) (auth.Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(auth.Principal)
	return p, ok
}

// writeJSON writes v as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes {"error": message} with the given status.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON reads a size-limited JSON body into v, refusing unknown fields
// and trailing data.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	if dec.More() {
		return errors.New("invalid JSON body: trailing data")
	}
	return nil
}

// auditEvent is one audit log line written by a handler.
type auditEvent struct {
	Action, Target, Outcome string
	Detail                  any // marshalled to JSON when not nil
}

// audit appends an entry for the request's principal (or "anonymous").
// A failure to write the audit log is reported to the server log only.
func (s *Server) audit(r *http.Request, e auditEvent) {
	actor := "anonymous"
	if p, ok := principalFrom(r.Context()); ok {
		actor = p.Name
	}
	entry := store.AuditEntry{At: s.cfg.Clock.Now(), Actor: actor, Action: e.Action,
		Target: e.Target, IP: s.clientIP(r).String(), Outcome: e.Outcome}
	if e.Detail != nil {
		detail, _ := json.Marshal(e.Detail)
		entry.Detail = string(detail)
	}
	if _, err := s.cfg.Store.AppendAudit(r.Context(), entry); err != nil {
		logf("audit write failed: %v", err)
	}
}

// logf writes an operational message to the standard logger.
func logf(format string, args ...any) { log.Printf("httpapi: "+format, args...) }
