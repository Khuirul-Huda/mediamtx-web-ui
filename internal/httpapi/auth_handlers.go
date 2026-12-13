package httpapi

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/netip"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	usernameRuleMessage   = "username may use lowercase letters, digits, '.', '_' and '-' (1 to 32 characters, starting with a letter or digit)"
	linkExpiredMessage    = "this link is not valid or has expired"
	flowExpiredMessage    = "the sign-up link or session expired, start again"
	badCredentialsMessage = "invalid username or password"
	badRecordMessage      = "the password record is invalid, start again"
	busyMessage           = "too many sign-ins in progress, try again shortly"
	internalErrorMessage  = "internal error"
	// auditLoginAction names sign-in attempts in the audit log.
	auditLoginAction = "auth.login"
)

// failure is the answer for a flow that cannot be finished.
type failure struct {
	status  int
	message string
}

var (
	// loginFailure answers a wrong password or an unknown login flow.
	loginFailure = failure{http.StatusUnauthorized, badCredentialsMessage}
	// registrationFailure answers an unknown or expired setup, enrollment or password flow.
	registrationFailure = failure{http.StatusBadRequest, flowExpiredMessage}
)

// userSummary is the user shape the UI reads after sign-in.
type userSummary struct {
	Name string     `json:"name"`
	Role store.Role `json:"role"`
}

// userAnswer wraps a user summary.
type userAnswer struct {
	User userSummary `json:"user"`
}

// registrationStartAnswer is the server's first reply to setup, enrollment or a password change.
type registrationStartAnswer struct {
	FlowID   string `json:"flowId"`
	Response string `json:"response"`
}

// finishBody carries a registration flow and the client's record.
type finishBody struct {
	FlowID string `json:"flowId"`
	Record string `json:"record"`
}

// requestBody carries the client's request message for a registration flow.
type requestBody struct {
	Request string `json:"request"`
}

// handleHealth reports that the server is up and which version runs.
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": s.cfg.Version})
}

// authStateAnswer tells the UI whether sign-in is on, whether setup is pending and who is signed in.
type authStateAnswer struct {
	AuthEnabled   bool         `json:"authEnabled"`
	SetupRequired bool         `json:"setupRequired"`
	User          *userSummary `json:"user"`
}

// handleAuthState reports the sign-in state for the UI.
func (s *Server) handleAuthState(w http.ResponseWriter, r *http.Request) {
	state := authStateAnswer{AuthEnabled: s.cfg.Mode == AuthRequired, User: currentUser(r)}
	if state.AuthEnabled {
		required, err := s.cfg.Auth.SetupRequired(r.Context())
		if err != nil {
			writeInternal(w, err)
			return
		}
		state.SetupRequired = required
	}
	writeJSON(w, http.StatusOK, state)
}

// currentUser returns the signed-in user, or nil when nobody is signed in.
func currentUser(r *http.Request) *userSummary {
	p, ok := principalFrom(r.Context())
	if !ok {
		return nil
	}
	return &userSummary{Name: p.Name, Role: p.Role}
}

// loginStartBody is the client's first OPAQUE message for a username.
type loginStartBody struct {
	Username string `json:"username"`
	KE1      string `json:"ke1"`
}

// loginStartAnswer is the server's reply to the first OPAQUE message.
type loginStartAnswer struct {
	FlowID string `json:"flowId"`
	KE2    string `json:"ke2"`
}

// handleLoginStart answers the client's first OPAQUE message for a username.
func (s *Server) handleLoginStart(w http.ResponseWriter, r *http.Request) {
	var body loginStartBody
	if !readBody(w, r, &body) {
		return
	}
	ke1, ok := decodeField(w, "ke1", body.KE1)
	if !ok {
		return
	}
	start, err := s.cfg.Auth.StartLogin(r.Context(), normalizeUsername(body.Username), ke1)
	if err != nil {
		writeAuthError(w, err, loginFailure)
		return
	}
	writeJSON(w, http.StatusOK, loginStartAnswer{FlowID: start.FlowID, KE2: encodeField(start.KE2)})
}

// loginFinishBody is the client's final OPAQUE message.
type loginFinishBody struct {
	FlowID string `json:"flowId"`
	KE3    string `json:"ke3"`
}

// handleLoginFinish completes a sign-in, sets the session cookie and audits the attempt.
func (s *Server) handleLoginFinish(w http.ResponseWriter, r *http.Request) {
	var body loginFinishBody
	if !readBody(w, r, &body) {
		return
	}
	ke3, ok := decodeField(w, "ke3", body.KE3)
	if !ok {
		return
	}
	client := auth.ClientInfo{IP: addressText(s.clientIP(r)), UserAgent: r.UserAgent()}
	login, err := s.cfg.Auth.FinishLogin(r.Context(), body.FlowID, ke3, client)
	if err != nil {
		s.auditBadLogin(r, err)
		writeAuthError(w, err, loginFailure)
		return
	}
	signedIn := withPrincipalRequest(r, login.Principal)
	s.audit(signedIn, auditEvent{Action: auditLoginAction, Target: login.Principal.Name, Outcome: "ok"})
	setSessionCookie(w, login.Token, login.ExpiresAt)
	writeJSON(w, http.StatusOK, userAnswer{User: summarize(login.Principal)})
}

// auditBadLogin records a refused sign-in. Other failures (busy, internal) are not sign-in refusals.
func (s *Server) auditBadLogin(r *http.Request, err error) {
	if errors.Is(err, auth.ErrInvalidCredentials) || errors.Is(err, auth.ErrUnknownFlow) {
		s.audit(r, auditEvent{Action: auditLoginAction, Outcome: "denied"})
	}
}

// handleLogout ends the session named by the cookie and clears the cookie. It is public so that a stale cookie can always be dropped.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := s.cfg.Auth.Logout(r.Context(), cookie.Value); err != nil {
			writeInternal(w, err)
			return
		}
		s.audit(r, auditEvent{Action: "auth.logout", Target: principalOf(r).Name, Outcome: "ok"})
	}
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// writeAuthError maps an auth service error onto an HTTP answer. flowErr answers a wrong or unknown flow.
func writeAuthError(w http.ResponseWriter, err error, flowErr failure) {
	switch {
	case errors.Is(err, auth.ErrBadUsername):
		writeError(w, http.StatusBadRequest, usernameRuleMessage)
	case errors.Is(err, auth.ErrBadToken):
		writeError(w, http.StatusUnauthorized, linkExpiredMessage)
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrUnknownFlow):
		writeError(w, flowErr.status, flowErr.message)
	case errors.Is(err, auth.ErrBadRecord):
		writeError(w, http.StatusBadRequest, badRecordMessage)
	case errors.Is(err, auth.ErrBusy):
		writeError(w, http.StatusServiceUnavailable, busyMessage)
	default:
		writeInternal(w, err)
	}
}

// writeInternal logs the real error and answers with a generic message, so no detail leaks.
func writeInternal(w http.ResponseWriter, err error) {
	logf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, internalErrorMessage)
}

// readBody decodes the JSON request body into v. On failure it answers 400 and reports false.
func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := decodeJSON(w, r, v); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}

// decodeField decodes one base64url field. On failure it answers 400 and reports false.
func decodeField(w http.ResponseWriter, name, value string) ([]byte, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		writeError(w, http.StatusBadRequest, name+" must be base64url")
		return nil, false
	}
	return raw, true
}

// encodeField encodes a binary protocol message as base64url without padding.
func encodeField(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

// normalizeUsername applies the one form in which usernames are stored and compared.
func normalizeUsername(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// addressText returns the text of addr, or the empty string when addr is not an address.
func addressText(addr netip.Addr) string {
	if !addr.IsValid() {
		return ""
	}
	return addr.String()
}

// summarize returns the name and role of a principal for an answer.
func summarize(p auth.Principal) userSummary {
	return userSummary{Name: p.Name, Role: p.Role}
}

// withPrincipalRequest returns r carrying p, so that audit entries name the principal.
func withPrincipalRequest(r *http.Request, p auth.Principal) *http.Request {
	return r.WithContext(withPrincipal(r.Context(), p))
}
