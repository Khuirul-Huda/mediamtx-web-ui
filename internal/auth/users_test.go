package auth_test

import (
	"errors"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestRemovingOnlyAdminReturnsErrLastAdmin(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))

	err := f.svc.RemoveUser(f.ctx, admin.UserID)

	if !errors.Is(err, auth.ErrLastAdmin) {
		t.Fatalf("RemoveUser error = %v, want ErrLastAdmin", err)
	}
}

func TestDemotingOnlyAdminReturnsErrLastAdmin(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))

	err := f.svc.ChangeRole(f.ctx, admin.UserID, store.RoleViewer)

	if !errors.Is(err, auth.ErrLastAdmin) {
		t.Fatalf("ChangeRole error = %v, want ErrLastAdmin", err)
	}
}

func TestDisablingOnlyAdminReturnsErrLastAdmin(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))

	err := f.svc.Disable(f.ctx, admin.UserID)

	if !errors.Is(err, auth.ErrLastAdmin) {
		t.Fatalf("Disable error = %v, want ErrLastAdmin", err)
	}
}

func TestDemotingAdminSucceedsWhenAnotherAdminExists(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))
	enroll(t, f, newUser{credentials{"ops", bobPassword}, store.RoleAdmin})

	err := f.svc.ChangeRole(f.ctx, admin.UserID, store.RoleViewer)

	if err != nil {
		t.Fatalf("ChangeRole with a second admin: %v", err)
	}
}

func TestCreateUserRejectsBadUsername(t *testing.T) {
	cases := map[string]string{
		"uppercase": "Bob",
		"empty":     "",
		"symbol":    "bob!",
		"too long":  "a234567890123456789012345678901234",
	}
	for name, username := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)

			_, _, err := f.svc.CreateUser(f.ctx, username, store.RoleViewer)

			if !errors.Is(err, auth.ErrBadUsername) {
				t.Fatalf("CreateUser(%q) error = %v, want ErrBadUsername", username, err)
			}
		})
	}
}

func TestAllowsRespectsRoleOrder(t *testing.T) {
	cases := []struct {
		name       string
		role, need store.Role
		want       bool
	}{
		{"admin allows admin", store.RoleAdmin, store.RoleAdmin, true},
		{"admin allows viewer", store.RoleAdmin, store.RoleViewer, true},
		{"operator allows operator", store.RoleOperator, store.RoleOperator, true},
		{"operator denies admin", store.RoleOperator, store.RoleAdmin, false},
		{"viewer denies operator", store.RoleViewer, store.RoleOperator, false},
		{"unknown role denies viewer", store.Role("bogus"), store.RoleViewer, false},
		{"admin denies unknown need", store.RoleAdmin, store.Role("bogus"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := auth.Allows(tc.role, tc.need); got != tc.want {
				t.Fatalf("Allows(%q, %q) = %v, want %v", tc.role, tc.need, got, tc.want)
			}
		})
	}
}
