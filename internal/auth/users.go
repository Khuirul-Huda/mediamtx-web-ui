package auth

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// usernamePattern is the only accepted username form: lowercase, starts with a letter or digit.
const usernamePattern = `^[a-z0-9][a-z0-9._-]{0,31}$`

// enrollmentLifetime is how long an enrollment or reset token stays valid.
const enrollmentLifetime = 24 * time.Hour

var usernameRule = regexp.MustCompile(usernamePattern)

// roleRanks orders the roles from least to most privileged. Unknown roles are absent.
var roleRanks = map[store.Role]int{
	store.RoleViewer:   1,
	store.RoleOperator: 2,
	store.RoleAdmin:    3,
}

// Allows reports whether role may perform an action that needs the need role or more.
func Allows(role store.Role, need store.Role) bool {
	have, haveKnown := roleRanks[role]
	want, wantKnown := roleRanks[need]
	return haveKnown && wantKnown && have >= want
}

func validUsername(name string) bool {
	return usernameRule.MatchString(name)
}

// CreateUser adds a user with no credential and returns an enrollment token for them.
func (s *Service) CreateUser(ctx context.Context, name string, role store.Role) (store.User, string, error) {
	if !validUsername(name) {
		return store.User{}, "", ErrBadUsername
	}
	credentialID, err := randomBytes(credentialIDBytes)
	if err != nil {
		return store.User{}, "", err
	}
	user, err := s.store.CreateUser(ctx, store.NewUser{Name: name, Role: role, CredentialID: credentialID})
	if err != nil {
		return store.User{}, "", fmt.Errorf("creating user: %w", err)
	}
	token, err := s.issueEnrollment(ctx, user.ID)
	if err != nil {
		return store.User{}, "", err
	}
	return user, token, nil
}

// ResetUser clears the user's credential, ends their sessions and returns a new enrollment token.
// It does not guard the last admin, so an administrator can always recover their account.
func (s *Service) ResetUser(ctx context.Context, userID int64) (string, error) {
	if err := s.store.SetUserRecord(ctx, userID, nil); err != nil {
		return "", fmt.Errorf("clearing user record: %w", err)
	}
	if err := s.store.DeleteUserSessions(ctx, userID); err != nil {
		return "", fmt.Errorf("ending user sessions: %w", err)
	}
	return s.issueEnrollment(ctx, userID)
}

// issueEnrollment stores a fresh enrollment token for userID, replacing any earlier one.
func (s *Service) issueEnrollment(ctx context.Context, userID int64) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	enrollment := store.Enrollment{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresAt: s.clock.Now().Add(enrollmentLifetime),
	}
	if err := s.store.PutEnrollment(ctx, enrollment); err != nil {
		return "", fmt.Errorf("storing enrollment: %w", err)
	}
	return token, nil
}

// RemoveUser deletes a user. It returns ErrLastAdmin when the user is the only active admin.
func (s *Service) RemoveUser(ctx context.Context, userID int64) error {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("loading user: %w", err)
	}
	if err := s.guardLastAdmin(ctx, user); err != nil {
		return err
	}
	if err := s.store.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	return nil
}

// ChangeRole sets a user's role. It returns ErrLastAdmin when this demotes the only active admin.
func (s *Service) ChangeRole(ctx context.Context, userID int64, role store.Role) error {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("loading user: %w", err)
	}
	if role != store.RoleAdmin {
		if err := s.guardLastAdmin(ctx, user); err != nil {
			return err
		}
	}
	if err := s.store.SetUserRole(ctx, userID, role); err != nil {
		return fmt.Errorf("setting role: %w", err)
	}
	return nil
}

// Disable blocks a user from signing in and ends their sessions. It returns ErrLastAdmin for the only active admin.
func (s *Service) Disable(ctx context.Context, userID int64) error {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("loading user: %w", err)
	}
	if err := s.guardLastAdmin(ctx, user); err != nil {
		return err
	}
	if err := s.store.DisableUser(ctx, userID); err != nil {
		return fmt.Errorf("disabling user: %w", err)
	}
	return s.LogoutUser(ctx, userID)
}

// guardLastAdmin returns ErrLastAdmin when user is the only active admin. The caller holds adminMu.
func (s *Service) guardLastAdmin(ctx context.Context, user store.User) error {
	if !isActiveAdmin(user) {
		return nil
	}
	admins, err := s.store.CountActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("counting admins: %w", err)
	}
	if admins <= 1 {
		return ErrLastAdmin
	}
	return nil
}

// isActiveAdmin matches the store's definition of an active admin: admin role, enabled, with a record.
func isActiveAdmin(user store.User) bool {
	return user.Role == store.RoleAdmin && !user.Disabled && user.Record != nil
}
