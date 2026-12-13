package store

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestRoleValidAcceptsOnlyKnownRoles(t *testing.T) {
	cases := []struct {
		role Role
		want bool
	}{
		{RoleAdmin, true},
		{RoleOperator, true},
		{RoleViewer, true},
		{Role(""), false},
		{Role("root"), false},
	}
	for _, tc := range cases {
		if got := tc.role.Valid(); got != tc.want {
			t.Errorf("Role(%q).Valid() = %v, want %v", tc.role, got, tc.want)
		}
	}
}

func TestCreateUserReturnsStoredFields(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	cred := newCredentialID(t)

	// Act
	u, err := s.CreateUser(context.Background(), NewUser{Name: "bob", Role: RoleOperator, CredentialID: cred})

	// Assert
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if u.ID == 0 || u.Name != "bob" || u.Role != RoleOperator {
		t.Errorf("got id=%d name=%q role=%q", u.ID, u.Name, u.Role)
	}
	if !bytes.Equal(u.CredentialID, cred) {
		t.Errorf("CredentialID mismatch")
	}
	if u.Record != nil || u.Disabled || u.FailedLogins != 0 || !u.LockedUntil.IsZero() {
		t.Errorf("new user not in initial state: %+v", u)
	}
	if u.CreatedAt.IsZero() || u.UpdatedAt.IsZero() {
		t.Errorf("timestamps not set: created=%v updated=%v", u.CreatedAt, u.UpdatedAt)
	}
}

func TestCreateUserWithUnknownRoleIsRejected(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.CreateUser(context.Background(), NewUser{Name: "x", Role: Role("root"), CredentialID: newCredentialID(t)})

	// Assert
	if err == nil {
		t.Fatal("CreateUser with unknown role succeeded, want error")
	}
}

func TestCreateUserDuplicateNameInOtherCaseReturnsConflict(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	createTestUser(t, s, "Alice")

	// Act
	_, err := s.CreateUser(context.Background(), NewUser{Name: "ALICE", Role: RoleViewer, CredentialID: newCredentialID(t)})

	// Assert
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("CreateUser(ALICE) error = %v, want ErrConflict", err)
	}
}

func TestUserByNameFindsUserIgnoringCase(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	created := createTestUser(t, s, "Carol")

	// Act
	got, err := s.UserByName(context.Background(), "carol")

	// Assert
	if err != nil {
		t.Fatalf("UserByName: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("UserByName id = %d, want %d", got.ID, created.ID)
	}
}

func TestUserByIDMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.UserByID(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("UserByID error = %v, want ErrNotFound", err)
	}
}

func TestListUsersOrdersByName(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	createTestUser(t, s, "carol")
	createTestUser(t, s, "alice")
	createTestUser(t, s, "Bob")

	// Act
	users, err := s.ListUsers(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	want := []string{"alice", "Bob", "carol"}
	if len(users) != len(want) {
		t.Fatalf("ListUsers returned %d users, want %d", len(users), len(want))
	}
	for i, name := range want {
		if users[i].Name != name {
			t.Errorf("users[%d].Name = %q, want %q", i, users[i].Name, name)
		}
	}
}

func TestCountActiveAdminsCountsOnlyEnabledEnrolledAdmins(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	enrolled := createTestUser(t, s, "admin1")
	createTestUser(t, s, "admin2") // not enrolled
	disabled := createTestUser(t, s, "admin3")
	mustSetRole(t, s, enrolled.ID, RoleAdmin)
	mustSetRole(t, s, disabled.ID, RoleAdmin)
	mustSetRole(t, s, createTestUser(t, s, "admin4").ID, RoleAdmin)
	mustSetRecord(t, s, enrolled.ID)
	mustSetRecord(t, s, disabled.ID)
	mustDisable(t, s, disabled.ID)

	// Act
	n, err := s.CountActiveAdmins(ctx)

	// Assert
	if err != nil {
		t.Fatalf("CountActiveAdmins: %v", err)
	}
	if n != 1 {
		t.Errorf("CountActiveAdmins = %d, want 1", n)
	}
}

func TestSetUserRoleMissingUserReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.SetUserRole(context.Background(), 404, RoleAdmin)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetUserRole error = %v, want ErrNotFound", err)
	}
}

func TestDisableAndEnableUserToggleDisabledFlag(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	u := createTestUser(t, s, "dave")

	// Act
	if err := s.DisableUser(ctx, u.ID); err != nil {
		t.Fatalf("DisableUser: %v", err)
	}
	disabled, _ := s.UserByID(ctx, u.ID)
	if err := s.EnableUser(ctx, u.ID); err != nil {
		t.Fatalf("EnableUser: %v", err)
	}
	enabled, _ := s.UserByID(ctx, u.ID)

	// Assert
	if !disabled.Disabled {
		t.Error("user not disabled after DisableUser")
	}
	if enabled.Disabled {
		t.Error("user still disabled after EnableUser")
	}
}
