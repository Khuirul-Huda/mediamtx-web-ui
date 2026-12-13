package httpapi

import (
	"net/http"
	"strings"
)

// handleSetupStart begins creating the first administrator from the setup token.
func (s *Server) handleSetupStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token    string `json:"token"`
		Username string `json:"username"`
		Request  string `json:"request"`
	}
	if !readBody(w, r, &body) {
		return
	}
	request, ok := decodeField(w, "request", body.Request)
	if !ok {
		return
	}
	start, err := s.cfg.Auth.StartSetup(r.Context(), body.Token, normalizeUsername(body.Username), request)
	if err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	writeJSON(w, http.StatusOK, registrationStartAnswer{FlowID: start.FlowID, Response: encodeField(start.Response)})
}

// handleEnrollPeek names the user an enrollment link is for, so the UI can greet them.
func (s *Server) handleEnrollPeek(w http.ResponseWriter, r *http.Request) {
	username, err := s.cfg.Auth.PeekEnrollment(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": username})
}

// enrollStartAnswer is the server's reply to an enrollment start.
type enrollStartAnswer struct {
	FlowID   string `json:"flowId"`
	Response string `json:"response"`
	Username string `json:"username"`
}

// handleEnrollStart begins an enrollment from a one-time token.
func (s *Server) handleEnrollStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token   string `json:"token"`
		Request string `json:"request"`
	}
	if !readBody(w, r, &body) {
		return
	}
	request, ok := decodeField(w, "request", body.Request)
	if !ok {
		return
	}
	start, username, err := s.cfg.Auth.StartEnrollment(r.Context(), body.Token, request)
	if err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	writeJSON(w, http.StatusOK, enrollStartAnswer{FlowID: start.FlowID, Response: encodeField(start.Response), Username: username})
}

// handleRegistrationFinish completes a setup or an enrollment. The route decides the audit action.
func (s *Server) handleRegistrationFinish(w http.ResponseWriter, r *http.Request) {
	var body finishBody
	if !readBody(w, r, &body) {
		return
	}
	record, ok := decodeField(w, "record", body.Record)
	if !ok {
		return
	}
	p, err := s.cfg.Auth.FinishRegistration(r.Context(), body.FlowID, record)
	if err != nil {
		writeAuthError(w, err, registrationFailure)
		return
	}
	s.audit(withPrincipalRequest(r, p), auditEvent{Action: registrationAction(r.URL.Path), Target: p.Name, Outcome: "ok"})
	writeJSON(w, http.StatusOK, userAnswer{User: summarize(p)})
}

// registrationAction names the audit action of a finished registration by the route it came through.
func registrationAction(urlPath string) string {
	if strings.HasSuffix(urlPath, "/setup/finish") {
		return "auth.setup"
	}
	return "auth.enroll"
}
