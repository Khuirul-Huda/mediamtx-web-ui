package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// adminSession signs the test cookie in as the administrator "root" (user 1).
func adminSession(env *testEnv) {
	signedInAs(env, auth.Principal{UserID: 1, Name: "root", Role: store.RoleAdmin}, freshSession(testEpoch))
}

// userRecord is a stored user with a fixed creation time.
func userRecord(id int64, name string, role store.Role) store.User {
	return store.User{ID: id, Name: name, Role: role, CreatedAt: testEpoch}
}

func TestUsersListMapsStoredFieldsAndLockState(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	enrolled := userRecord(2, "alice", store.RoleAdmin)
	enrolled.Record = []byte{1}
	locked := userRecord(3, "bob", store.RoleViewer)
	locked.LockedUntil = testEpoch.Add(time.Hour)
	expired := userRecord(4, "carol", store.RoleViewer)
	expired.LockedUntil = testEpoch.Add(-time.Hour)
	env.store.listUsers = func(context.Context) ([]store.User, error) {
		return []store.User{enrolled, locked, expired}, nil
	}

	rec := env.serve(withSessionCookie(getRequest("/api/v1/users")))

	var body struct {
		Items []struct {
			Name        string     `json:"name"`
			Enrolled    bool       `json:"enrolled"`
			LockedUntil *time.Time `json:"lockedUntil"`
		} `json:"items"`
	}
	decodeBody(t, rec, &body)
	if len(body.Items) != 3 {
		t.Fatalf("items = %d, want 3", len(body.Items))
	}
	if !body.Items[0].Enrolled || body.Items[1].Enrolled {
		t.Fatalf("enrolled flags = %v, %v, want true then false", body.Items[0].Enrolled, body.Items[1].Enrolled)
	}
	if body.Items[1].LockedUntil == nil || body.Items[2].LockedUntil != nil {
		t.Fatalf("lockedUntil = %v, %v, want a time for bob and null for carol", body.Items[1].LockedUntil, body.Items[2].LockedUntil)
	}
}

func TestUserCreateAnswers201WithEscapedEnrollURL(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	env.auth.createUser = func(_ context.Context, name string, role store.Role) (store.User, string, error) {
		return userRecord(4, name, role), "a+b/c=", nil
	}
	body := map[string]string{"name": "dan", "role": "viewer"}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/users", body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var answer struct {
		EnrollURL string `json:"enrollUrl"`
	}
	decodeBody(t, rec, &answer)
	if want := "/#/enroll?token=" + url.QueryEscape("a+b/c="); answer.EnrollURL != want {
		t.Fatalf("enrollUrl = %q, want %q", answer.EnrollURL, want)
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != "user.create" || audits[0].Target != "dan" {
		t.Fatalf("audit = %+v, want user.create for dan", audits)
	}
}

func TestUserCreateMapsInputAndConflictErrors(t *testing.T) {
	cases := []struct {
		name       string
		body       map[string]string
		createErr  error
		wantStatus int
		wantError  string
	}{
		{"unknown role is refused before the service", map[string]string{"name": "x", "role": "root"}, nil,
			http.StatusBadRequest, "role must be admin, operator or viewer"},
		{"bad username is named", map[string]string{"name": "B@d", "role": "viewer"}, auth.ErrBadUsername,
			http.StatusBadRequest, usernameRuleMessage},
		{"duplicate name conflicts", map[string]string{"name": "dup", "role": "viewer"}, store.ErrConflict,
			http.StatusConflict, "a user with this name exists"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			env.auth.createUser = func(context.Context, string, store.Role) (store.User, string, error) {
				return store.User{}, "", tc.createErr
			}

			rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPost, "/api/v1/users", tc.body)))

			assertJSONError(t, rec, tc.wantStatus, tc.wantError)
		})
	}
}

func TestUserPatchNeedsExactlyOneOfRoleOrDisabled(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
	}{
		{"neither field", map[string]any{}},
		{"both fields", map[string]any{"role": "operator", "disabled": true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)

			rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPatch, "/api/v1/users/2", tc.body)))

			assertJSONError(t, rec, http.StatusBadRequest, "send exactly one of role or disabled")
		})
	}
}

func TestUserPatchChangesRoleAndAnswersUpdatedUser(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	current := userRecord(2, "bob", store.RoleViewer)
	env.store.userByID = func(context.Context, int64) (store.User, error) { return current, nil }
	env.auth.changeRole = func(_ context.Context, id int64, role store.Role) error {
		if id != 2 || role != store.RoleOperator {
			t.Errorf("ChangeRole(%d, %s), want (2, operator)", id, role)
		}
		current.Role = role
		return nil
	}

	rec := env.serve(withSessionCookie(unsafeRequest(t, http.MethodPatch, "/api/v1/users/2", map[string]string{"role": "operator"})))

	var answer struct {
		Role string `json:"role"`
	}
	decodeBody(t, rec, &answer)
	if rec.Code != http.StatusOK || answer.Role != "operator" {
		t.Fatalf("status %d role %q, want 200 operator", rec.Code, answer.Role)
	}
	if audits := env.store.auditEntries(); len(audits) != 1 || audits[0].Action != "user.role" {
		t.Fatalf("audit = %+v, want user.role", audits)
	}
}
