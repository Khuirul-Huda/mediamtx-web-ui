package httpapi

import (
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// recentSignInWindow is how long after signing in a password may be changed without signing in again.
const recentSignInWindow = 10 * time.Minute

// reSignInMessage asks for a fresh sign-in before a password change.
const reSignInMessage = "sign in again to change your password"

// signInOffMessage explains why password routes do nothing when sign-in is off.
const signInOffMessage = "sign-in is turned off on this server"

// refuseWhenSignInOff answers 400 and reports true when sign-in is off, so there is no password to change.
func (s *Server) refuseWhenSignInOff(w http.ResponseWriter) bool {
	if s.cfg.Mode != AuthDisabled {
		return false
	}
	writeError(w, http.StatusBadRequest, signInOffMessage)
	return true
}

// meAnswer describes the signed-in user.
type meAnswer struct {
	Name string     `json:"name"`
	Role store.Role `json:"role"`
}

// handleMe describes the signed-in user.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	writeJSON(w, http.StatusOK, meAnswer{Name: p.Name, Role: p.Role})
}

// handlePasswordStart begins a password change. It needs a sign-in within recentSignInWindow.
func (s *Server) handlePasswordStart(w http.ResponseWriter, r *http.Request) {
	if s.refuseWhenSignInOff(w) {
		return
	}
	sess, ok := sessionFrom(r.Context())
	if !ok || s.cfg.Clock.Now().Sub(sess.AuthenticatedAt) > recentSignInWindow {
		writeError(w, http.StatusUnauthorized, reSignInMessage)
		return
	}
	var body requestBody
	if !readBody(w, r, &body) {
		return
	}
	request, ok := decodeField(w, "request", body.Request)
	if !ok {
		return
	}
	start, err := s.cfg.Auth.StartPasswordChange(r.Context(), principalOf(r), request)
	if err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	writeJSON(w, http.StatusOK, registrationStartAnswer{FlowID: start.FlowID, Response: encodeField(start.Response)})
}

// handlePasswordFinish stores the new password. That ends every session of the user, so the caller's cookie is cleared too.
func (s *Server) handlePasswordFinish(w http.ResponseWriter, r *http.Request) {
	if s.refuseWhenSignInOff(w) {
		return
	}
	var body finishBody
	if !readBody(w, r, &body) {
		return
	}
	record, ok := decodeField(w, "record", body.Record)
	if !ok {
		return
	}
	if _, err := s.cfg.Auth.FinishRegistration(r.Context(), body.FlowID, record); err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	s.audit(r, auditEvent{Action: "auth.password", Target: principalOf(r).Name, Outcome: "ok"})
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// handleStreamToken issues a new stream token for the caller. The token is shown once and replaces the old one.
func (s *Server) handleStreamToken(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	token, err := s.cfg.Auth.RotateStreamToken(r.Context(), p.UserID)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "streamtoken.rotate", Target: p.Name, Outcome: "ok"})
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
