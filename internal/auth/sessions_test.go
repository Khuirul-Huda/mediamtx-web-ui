package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	sessionStep     = 30 * time.Minute
	firstActivityAt = 59 * time.Minute
	sessionLifetime = 12 * time.Hour
)

func TestSessionExpiresAfterOneHourWithoutActivity(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(firstActivityAt)
	if _, _, err := f.svc.Authenticate(f.ctx, result.Token); err != nil {
		t.Fatalf("Authenticate before idle timeout: %v", err)
	}

	f.clock.Advance(time.Hour)

	_, _, err = f.svc.Authenticate(f.ctx, result.Token)
	if !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("Authenticate after idle timeout error = %v, want ErrSessionInvalid", err)
	}
}

func TestActiveSessionExpiresAfterTwelveHours(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	for elapsed := time.Duration(0); elapsed < sessionLifetime-sessionStep; elapsed += sessionStep {
		f.clock.Advance(sessionStep)
		if _, _, err := f.svc.Authenticate(f.ctx, result.Token); err != nil {
			t.Fatalf("Authenticate after %v of activity: %v", elapsed+sessionStep, err)
		}
	}

	f.clock.Advance(sessionStep)

	_, _, err = f.svc.Authenticate(f.ctx, result.Token)
	if !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("Authenticate at twelve hours error = %v, want ErrSessionInvalid", err)
	}
}

func TestDisabledUserSessionIsInvalid(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	bob := enroll(t, f, newUser{credentials{"bob", bobPassword}, store.RoleViewer})
	result, err := login(f, "bob", bobPassword)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.svc.Disable(f.ctx, bob.UserID); err != nil {
		t.Fatal(err)
	}

	_, _, err = f.svc.Authenticate(f.ctx, result.Token)
	if !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("Authenticate for disabled user error = %v, want ErrSessionInvalid", err)
	}
}

func TestLogoutUserInvalidatesEverySessionOfUser(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	first, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	second, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.svc.LogoutUser(f.ctx, first.Principal.UserID); err != nil {
		t.Fatal(err)
	}

	for _, token := range []string{first.Token, second.Token} {
		if _, _, err := f.svc.Authenticate(f.ctx, token); !errors.Is(err, auth.ErrSessionInvalid) {
			t.Fatalf("Authenticate after LogoutUser error = %v, want ErrSessionInvalid", err)
		}
	}
}

func TestSweepDeletesExpiredSessions(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(sessionLifetime + time.Minute)

	if err := f.svc.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}

	_, err = f.db.SessionByHash(f.ctx, sha256Of(result.Token))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired session still stored, error = %v", err)
	}
}
