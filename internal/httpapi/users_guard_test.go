package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestUserPatchDisabledFlagDisablesOrEnables(t *testing.T) {
	cases := []struct {
		name       string
		disabled   bool
		wantAction string
	}{
		{"disabled true disables the user", true, "user.disable"},
		{"disabled false re-enables the user", false, "user.enable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			env.store.userByID = func(context.Context, int64) (store.User, error) {
				return userRecord(2, "bob", store.RoleViewer), nil
			}
			var calls []string
			env.auth.disable = func(context.Context, int64) error { calls = append(calls, "disable"); return nil }
			env.store.enableUser = func(context.Context, int64) error { calls = append(calls, "enable"); return nil }
			body := map[string]bool{"disabled": tc.disabled}

			rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPatch, "/api/v1/users/2", body)))

			if rec.Code != http.StatusOK || len(calls) != 1 {
				t.Fatalf("status %d calls %v, want 200 and one call", rec.Code, calls)
			}
			if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != tc.wantAction {
				t.Fatalf("audit = %+v, want %s", audits, tc.wantAction)
			}
		})
	}
}

func TestUserPatchMapsLastAdminAndMissingUser(t *testing.T) {
	cases := []struct {
		name       string
		get        error
		change     error
		wantStatus int
		wantError  string
	}{
		{"last active admin keeps its role", nil, auth.ErrLastAdmin, http.StatusConflict, "keep at least one active admin"},
		{"missing user is not found", store.ErrNotFound, nil, http.StatusNotFound, "not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			env.store.userByID = func(context.Context, int64) (store.User, error) {
				return userRecord(2, "bob", store.RoleAdmin), tc.get
			}
			env.auth.changeRole = func(context.Context, int64, store.Role) error { return tc.change }

			rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPatch, "/api/v1/users/2", map[string]string{"role": "viewer"})))

			assertJSONError(t, rec, tc.wantStatus, tc.wantError)
		})
	}
}

func TestAdminCannotDisableOrDeleteThemself(t *testing.T) {
	cases := []struct {
		name   string
		method string
		body   any
		want   string
	}{
		{"disable", http.MethodPatch, map[string]bool{"disabled": true}, "you cannot disable your own account"},
		{"delete", http.MethodDelete, nil, "you cannot delete your own account"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			env.auth.disable = func(context.Context, int64) error {
				t.Error("the admin was disabled")
				return nil
			}
			env.auth.removeUser = func(context.Context, int64) error {
				t.Error("the admin was deleted")
				return nil
			}

			rec := env.serve(withSessionCookie(unsafeRequest(t, tc.method, "/api/v1/users/1", tc.body)))

			assertJSONError(t, rec, http.StatusBadRequest, tc.want)
		})
	}
}

func TestUserDeleteAnswers204AuditsAndMapsLastAdmin(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	env.store.userByID = func(context.Context, int64) (store.User, error) {
		return userRecord(2, "bob", store.RoleViewer), nil
	}
	env.auth.removeUser = func(context.Context, int64) error { return nil }

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodDelete, "/api/v1/users/2", nil)))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != "user.delete" || audits[0].Target != "bob" {
		t.Fatalf("audit = %+v, want user.delete for bob", audits)
	}
}

func TestUserDeleteOfLastAdminAnswers409(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	env.store.userByID = func(context.Context, int64) (store.User, error) {
		return userRecord(2, "bob", store.RoleAdmin), nil
	}
	env.auth.removeUser = func(context.Context, int64) error { return auth.ErrLastAdmin }

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodDelete, "/api/v1/users/2", nil)))

	assertJSONError(t, rec, http.StatusConflict, "keep at least one active admin")
}

func TestUserResetAnswersEnrollURLAndAudits(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	env.store.userByID = func(context.Context, int64) (store.User, error) {
		return userRecord(2, "bob", store.RoleViewer), nil
	}
	env.auth.resetUser = func(context.Context, int64) (string, error) { return "reset-token", nil }

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/users/2/reset", nil)))

	var answer struct {
		EnrollURL string `json:"enrollUrl"`
	}
	decodeBody(t, rec, &answer)
	if answer.EnrollURL != "/#/enroll?token=reset-token" {
		t.Fatalf("enrollUrl = %q", answer.EnrollURL)
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || strings.Contains(audits[0].Detail, "reset-token") {
		t.Fatalf("audit = %+v, want one user.reset without the token", audits)
	}
}
