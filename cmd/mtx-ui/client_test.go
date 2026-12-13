package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
)

// sessionCookieName is the browser session cookie that mtx-ui sets.
const sessionCookieName = "__Host-mtxui_session"

// csrfHeader is the header every unsafe request must carry.
const csrfHeader = "X-MTXUI"

// apiClient talks JSON to mtx-ui over HTTP the way the browser does: it keeps the session cookie
// and sends the CSRF header on unsafe methods.
type apiClient struct {
	t       *testing.T
	base    string
	http    *http.Client
	session string
}

// newAPIClient returns a client for base that uses httpClient, which must trust the server.
func newAPIClient(t *testing.T, base string, httpClient *http.Client) *apiClient {
	return &apiClient{t: t, base: base, http: httpClient}
}

// apiRequest describes one HTTP call: method, path relative to the server, and an optional JSON body.
type apiRequest struct {
	method string
	path   string
	body   any
}

// req builds an apiRequest.
func req(method, path string, body any) apiRequest {
	return apiRequest{method: method, path: path, body: body}
}

// call sends a request with the CSRF header and returns the status and body.
func (c *apiClient) call(r apiRequest) (int, []byte) {
	c.t.Helper()
	return c.send(r, "1")
}

// callWithoutCSRF sends a request without the CSRF header.
func (c *apiClient) callWithoutCSRF(r apiRequest) (int, []byte) {
	c.t.Helper()
	return c.send(r, "")
}

// send performs one request. An empty csrf value leaves the header out.
func (c *apiClient) send(r apiRequest, csrf string) (int, []byte) {
	c.t.Helper()
	var reader io.Reader
	if r.body != nil {
		encoded, err := json.Marshal(r.body)
		if err != nil {
			c.t.Fatalf("encoding body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	httpReq, err := http.NewRequest(r.method, c.base+r.path, reader)
	if err != nil {
		c.t.Fatalf("building request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if csrf != "" {
		httpReq.Header.Set(csrfHeader, csrf)
	}
	if c.session != "" {
		httpReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: c.session})
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		c.t.Fatalf("%s %s: %v", r.method, r.path, err)
	}
	defer resp.Body.Close()
	c.rememberSession(resp)
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatalf("reading %s %s: %v", r.method, r.path, err)
	}
	return resp.StatusCode, data
}

// rememberSession keeps the cookie the server set, or forgets it when the server cleared it.
func (c *apiClient) rememberSession(resp *http.Response) {
	for _, cookie := range resp.Cookies() {
		if cookie.Name != sessionCookieName {
			continue
		}
		c.session = cookie.Value
		if cookie.MaxAge < 0 {
			c.session = ""
		}
	}
}

// mustCall sends a request and fails the test unless the status is want.
func (c *apiClient) mustCall(want int, r apiRequest) []byte {
	c.t.Helper()
	status, data := c.call(r)
	if status != want {
		c.t.Fatalf("%s %s = %d (%s), want %d", r.method, r.path, status, data, want)
	}
	return data
}

// registerWithSetup creates the first administrator with the setup token and signs them in.
func (c *apiClient) registerWithSetup(token, name, password string) {
	c.t.Helper()
	flows := opaqueclient.NewFlows()
	handle, request, err := flows.RegistrationStart([]byte(password))
	if err != nil {
		c.t.Fatalf("setup registration start: %v", err)
	}
	var start struct {
		FlowID   string `json:"flowId"`
		Response string `json:"response"`
	}
	data := c.mustCall(http.StatusOK, req(http.MethodPost, "/api/v1/auth/setup/start",
		map[string]string{"token": token, "username": name, "request": b64(request)}))
	mustUnmarshal(c.t, data, &start)
	c.finishRegistration(pendingRegistration{flows, handle, start.FlowID, start.Response, name}, "/api/v1/auth/setup/finish")
}

// enroll completes a one-time enrollment token with a new password.
func (c *apiClient) enroll(token, password string) string {
	c.t.Helper()
	flows := opaqueclient.NewFlows()
	handle, request, err := flows.RegistrationStart([]byte(password))
	if err != nil {
		c.t.Fatalf("enrollment start: %v", err)
	}
	var start struct {
		FlowID   string `json:"flowId"`
		Response string `json:"response"`
		Username string `json:"username"`
	}
	data := c.mustCall(http.StatusOK, req(http.MethodPost, "/api/v1/auth/enroll/start",
		map[string]string{"token": token, "request": b64(request)}))
	mustUnmarshal(c.t, data, &start)
	c.finishRegistration(pendingRegistration{flows, handle, start.FlowID, start.Response, start.Username}, "/api/v1/auth/enroll/finish")
	return start.Username
}

// pendingRegistration is a registration the client has started and must now finish.
type pendingRegistration struct {
	flows    *opaqueclient.Flows
	handle   opaqueclient.Handle
	flowID   string
	response string
	name     string
}

// finishRegistration computes the registration record and posts it to the finish route.
func (c *apiClient) finishRegistration(p pendingRegistration, route string) {
	c.t.Helper()
	record, err := p.flows.RegistrationFinish(p.handle, unb64(c.t, p.response), p.name)
	if err != nil {
		c.t.Fatalf("registration finish: %v", err)
	}
	c.mustCall(http.StatusOK, req(http.MethodPost, route, map[string]string{"flowId": p.flowID, "record": b64(record)}))
}

// login runs the OPAQUE sign-in and keeps the session cookie.
func (c *apiClient) login(name, password string) {
	c.t.Helper()
	flows := opaqueclient.NewFlows()
	handle, ke1, err := flows.LoginStart([]byte(password))
	if err != nil {
		c.t.Fatalf("login start: %v", err)
	}
	var start struct {
		FlowID string `json:"flowId"`
		KE2    string `json:"ke2"`
	}
	data := c.mustCall(http.StatusOK, req(http.MethodPost, "/api/v1/auth/login/start",
		map[string]string{"username": name, "ke1": b64(ke1)}))
	mustUnmarshal(c.t, data, &start)
	ke3, err := flows.LoginFinish(handle, unb64(c.t, start.KE2), name)
	if err != nil {
		c.t.Fatalf("login finish: %v", err)
	}
	c.mustCall(http.StatusOK, req(http.MethodPost, "/api/v1/auth/login/finish",
		map[string]string{"flowId": start.FlowID, "ke3": b64(ke3)}))
}

// b64 encodes bytes the way mtx-ui expects binary fields: base64url without padding.
func b64(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// unb64 decodes a base64url field, failing the test when it is malformed.
func unb64(t *testing.T, field string) []byte {
	t.Helper()
	data, err := base64.RawURLEncoding.DecodeString(field)
	if err != nil {
		t.Fatalf("decoding field: %v", err)
	}
	return data
}

// mustUnmarshal decodes JSON or fails the test.
func mustUnmarshal(t *testing.T, data []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("decoding %s: %v", data, err)
	}
}
