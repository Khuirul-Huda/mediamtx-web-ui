package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const enrollmentLifetime = 24 * time.Hour

func TestEnrolledUserCanLogIn(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	enroll(t, f, newUser{credentials{"bob", bobPassword}, store.RoleViewer})

	_, err := login(f, "bob", bobPassword)

	if err != nil {
		t.Fatalf("login after enrollment: %v", err)
	}
}

func TestPeekEnrollmentReturnsUsernameForValidToken(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	_, token, err := f.svc.CreateUser(f.ctx, "bob", store.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}

	name, err := f.svc.PeekEnrollment(f.ctx, token)

	if err != nil || name != "bob" {
		t.Fatalf("PeekEnrollment = %q, %v; want \"bob\", nil", name, err)
	}
}

func TestEnrollmentTokenIsSingleUse(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	_, token, err := f.svc.CreateUser(f.ctx, "bob", store.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	flowID, record := register(t, beginEnrollment(f, token), credentials{"bob", bobPassword})
	if _, err := f.svc.FinishRegistration(f.ctx, flowID, record); err != nil {
		t.Fatal(err)
	}

	_, _, err = f.svc.StartEnrollment(f.ctx, token, nil)

	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("StartEnrollment with used token error = %v, want ErrBadToken", err)
	}
}

func TestEnrollmentTokenExpiresAfterTwentyFourHours(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	_, token, err := f.svc.CreateUser(f.ctx, "bob", store.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(enrollmentLifetime)

	_, err = f.svc.PeekEnrollment(f.ctx, token)

	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("PeekEnrollment after 24h error = %v, want ErrBadToken", err)
	}
}

func TestResetUserLogsOutAndRequiresNewEnrollment(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	bob := enroll(t, f, newUser{credentials{"bob", bobPassword}, store.RoleViewer})
	result, err := login(f, "bob", bobPassword)
	if err != nil {
		t.Fatal(err)
	}

	token, err := f.svc.ResetUser(f.ctx, bob.UserID)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := f.svc.Authenticate(f.ctx, result.Token); !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("old session after reset error = %v, want ErrSessionInvalid", err)
	}
	if _, err := login(f, "bob", bobPassword); !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("login with old password after reset error = %v", err)
	}
	if name, err := f.svc.PeekEnrollment(f.ctx, token); err != nil || name != "bob" {
		t.Fatalf("PeekEnrollment after reset = %q, %v", name, err)
	}
}

func TestPasswordChangeLogsOutAndAcceptsNewPassword(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	principal, _, err := f.svc.Authenticate(f.ctx, result.Token)
	if err != nil {
		t.Fatal(err)
	}
	begin := func(request []byte) (auth.RegistrationStart, error) {
		return f.svc.StartPasswordChange(f.ctx, principal, request)
	}
	flowID, record := register(t, begin, credentials{adminName, newPassword})

	if _, err := f.svc.FinishRegistration(f.ctx, flowID, record); err != nil {
		t.Fatalf("FinishRegistration: %v", err)
	}

	if _, _, err := f.svc.Authenticate(f.ctx, result.Token); !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("old session after password change error = %v, want ErrSessionInvalid", err)
	}
	if _, err := login(f, adminName, adminPassword); !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("login with old password error = %v", err)
	}
	if _, err := login(f, adminName, newPassword); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}
