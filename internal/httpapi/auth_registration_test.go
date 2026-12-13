package httpapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestSetupStartRejectsBadTokenWith401(t *testing.T) {
	env := newTestServer(t)
	env.auth.startSetup = func(context.Context, string, string, []byte) (auth.RegistrationStart, error) {
		return auth.RegistrationStart{}, auth.ErrBadToken
	}
	body := map[string]string{"token": "wrong", "username": "admin", "request": b64("req")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/setup/start", body))

	assertJSONError(t, rec, http.StatusUnauthorized, "this link is not valid or has expired")
}

func TestSetupStartAnswersFlowAndResponse(t *testing.T) {
	env := newTestServer(t)
	env.auth.startSetup = func(_ context.Context, token, username string, request []byte) (auth.RegistrationStart, error) {
		if token != "setup-token" || username != "admin" || string(request) != "req" {
			return auth.RegistrationStart{}, errors.New("unexpected arguments")
		}
		return auth.RegistrationStart{FlowID: "flow-s", Response: []byte("resp")}, nil
	}
	body := map[string]string{"token": "setup-token", "username": "admin", "request": b64("req")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/setup/start", body))

	var answer map[string]string
	decodeBody(t, rec, &answer)
	if answer["flowId"] != "flow-s" || answer["response"] != b64("resp") {
		t.Fatalf("answer = %v, want flowId flow-s and base64url response", answer)
	}
}

func TestEnrollPeekReturnsUsernameAndRejectsUnknownToken(t *testing.T) {
	cases := []struct {
		name       string
		peekErr    error
		wantStatus int
	}{
		{"valid token names the user", nil, http.StatusOK},
		{"unknown token is refused", auth.ErrBadToken, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			env.auth.peekEnrollment = func(context.Context, string) (string, error) {
				return "bob", tc.peekErr
			}

			rec := env.serve(getRequest("/api/v1/auth/enroll?token=abc"))

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.peekErr == nil {
				var answer map[string]string
				decodeBody(t, rec, &answer)
				if answer["username"] != "bob" {
					t.Fatalf("username = %q, want bob", answer["username"])
				}
			}
		})
	}
}

func TestEnrollStartAnswersFlowResponseAndUsername(t *testing.T) {
	env := newTestServer(t)
	env.auth.startEnrollment = func(context.Context, string, []byte) (auth.RegistrationStart, string, error) {
		return auth.RegistrationStart{FlowID: "flow-e", Response: []byte("r")}, "bob", nil
	}
	body := map[string]string{"token": "tok", "request": b64("req")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/enroll/start", body))

	var answer map[string]string
	decodeBody(t, rec, &answer)
	if answer["flowId"] != "flow-e" || answer["username"] != "bob" || answer["response"] != b64("r") {
		t.Fatalf("answer = %v, want flowId, response and username", answer)
	}
}

func TestRegistrationFinishWithUnknownFlowAsksToStartAgain(t *testing.T) {
	env := newTestServer(t)
	env.auth.finishRegistration = func(context.Context, string, []byte) (auth.Principal, error) {
		return auth.Principal{}, auth.ErrUnknownFlow
	}
	body := map[string]string{"flowId": "old", "record": b64("rec")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/setup/finish", body))

	assertJSONError(t, rec, http.StatusBadRequest, "the sign-up link or session expired, start again")
}

func TestRegistrationFinishAuditsSetupOrEnrollmentByPath(t *testing.T) {
	cases := []struct {
		path, wantAction string
	}{
		{"/api/v1/auth/setup/finish", "auth.setup"},
		{"/api/v1/auth/enroll/finish", "auth.enroll"},
	}
	for _, tc := range cases {
		t.Run(tc.wantAction, func(t *testing.T) {
			env := newTestServer(t)
			env.auth.finishRegistration = func(context.Context, string, []byte) (auth.Principal, error) {
				return auth.Principal{UserID: 3, Name: "carol", Role: store.RoleOperator}, nil
			}
			body := map[string]string{"flowId": "f", "record": b64("rec")}

			rec := env.serve(unsafeRequest(t, http.MethodPost, tc.path, body))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if cookieNamed(rec, testCookieName) != nil {
				t.Fatal("registration signed the user in; the user must log in next")
			}
			audits := env.store.auditEntries()
			if len(audits) != 1 || audits[0].Action != tc.wantAction || audits[0].Target != "carol" {
				t.Fatalf("audit = %+v, want %s for carol", audits, tc.wantAction)
			}
		})
	}
}

func TestRegistrationFinishWithBadRecordAsksToStartAgain(t *testing.T) {
	env := newTestServer(t)
	env.auth.finishRegistration = func(context.Context, string, []byte) (auth.Principal, error) {
		return auth.Principal{}, auth.ErrBadRecord
	}
	body := map[string]string{"flowId": "f", "record": b64("junk")}

	rec := env.serve(unsafeRequest(t, http.MethodPost, "/api/v1/auth/setup/finish", body))

	assertJSONError(t, rec, http.StatusBadRequest, "the password record is invalid, start again")
}
