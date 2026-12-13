package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	sessionTokenLength = 43
	lockoutDuration    = 15 * time.Minute
)

func TestLoginWithRegisteredPasswordReturnsAuthenticatingToken(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))

	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	principal, _, err := f.svc.Authenticate(f.ctx, result.Token)

	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if len(result.Token) != sessionTokenLength || principal.Name != adminName {
		t.Fatalf("token length %d, principal %+v", len(result.Token), principal)
	}
}

func TestLogoutInvalidatesSessionToken(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.svc.Logout(f.ctx, result.Token); err != nil {
		t.Fatal(err)
	}

	_, _, err = f.svc.Authenticate(f.ctx, result.Token)
	if !errors.Is(err, auth.ErrSessionInvalid) {
		t.Fatalf("Authenticate after logout error = %v, want ErrSessionInvalid", err)
	}
}

func TestSessionIsStoredAsHashOfToken(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	result, err := login(f, adminName, adminPassword)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.db.SessionByHash(f.ctx, sha256Of(result.Token))
	if err != nil {
		t.Fatalf("session not found under SHA-256 of token: %v", err)
	}
	_, err = f.db.SessionByHash(f.ctx, []byte(result.Token))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("session found under raw token, error = %v", err)
	}
}

func TestWrongPasswordReturnsInvalidCredentialsAndCountsAttempt(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))

	_, err := login(f, adminName, wrongPassword)

	if !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want opaqueclient.ErrInvalidCredentials", err)
	}
	if got := userNamed(t, f, adminName).FailedLogins; got != 1 {
		t.Fatalf("FailedLogins = %d, want 1", got)
	}
}

func TestFifthAttemptLocksAccountForFifteenMinutes(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	for range lockoutAttempts - 1 {
		abandonedLogin(t, f, adminName)
	}
	if locked := userNamed(t, f, adminName).LockedUntil; !locked.IsZero() {
		t.Fatalf("locked after %d attempts, want unlocked", lockoutAttempts-1)
	}

	abandonedLogin(t, f, adminName)

	user := userNamed(t, f, adminName)
	if want := f.clock.now.Add(lockoutDuration); !user.LockedUntil.Equal(want) {
		t.Fatalf("LockedUntil = %v, want %v", user.LockedUntil, want)
	}
}

func TestLockedAccountFailsEvenWithRightPassword(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	for range lockoutAttempts {
		abandonedLogin(t, f, adminName)
	}

	_, err := login(f, adminName, adminPassword)

	if !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want opaqueclient.ErrInvalidCredentials", err)
	}
}

func TestLockExpiresAfterFifteenMinutes(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	for range lockoutAttempts {
		abandonedLogin(t, f, adminName)
	}
	f.clock.Advance(lockoutDuration)

	_, err := login(f, adminName, adminPassword)

	if err != nil {
		t.Fatalf("login after lock expiry: %v", err)
	}
}

func TestSuccessfulLoginClearsFailedAttempts(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	for range 3 {
		abandonedLogin(t, f, adminName)
	}

	if _, err := login(f, adminName, adminPassword); err != nil {
		t.Fatal(err)
	}

	if got := userNamed(t, f, adminName).FailedLogins; got != 0 {
		t.Fatalf("FailedLogins = %d, want 0", got)
	}
}

func TestUnknownUserStartReturnsKE2OfSameLengthAsRealUser(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	_, ke1, err := opaqueclient.NewFlows().LoginStart([]byte(adminPassword))
	if err != nil {
		t.Fatal(err)
	}

	real, err := f.svc.StartLogin(f.ctx, adminName, ke1)
	if err != nil {
		t.Fatal(err)
	}
	unknown, err := f.svc.StartLogin(f.ctx, "nobody", ke1)
	if err != nil {
		t.Fatal(err)
	}

	if len(real.KE2) != len(unknown.KE2) {
		t.Fatalf("KE2 lengths differ: real %d, unknown %d", len(real.KE2), len(unknown.KE2))
	}
}

func TestUnknownUserFinishFailsWithInvalidCredentials(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	_, ke1, err := opaqueclient.NewFlows().LoginStart([]byte(adminPassword))
	if err != nil {
		t.Fatal(err)
	}
	start, err := f.svc.StartLogin(f.ctx, "nobody", ke1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.FinishLogin(f.ctx, start.FlowID, []byte("not a KE3"), auth.ClientInfo{})

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginFlowCannotBeFinishedTwice(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	flows := opaqueclient.NewFlows()
	handle, ke1, err := flows.LoginStart([]byte(adminPassword))
	if err != nil {
		t.Fatal(err)
	}
	start, err := f.svc.StartLogin(f.ctx, adminName, ke1)
	if err != nil {
		t.Fatal(err)
	}
	ke3, err := flows.LoginFinish(handle, start.KE2, adminName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.FinishLogin(f.ctx, start.FlowID, ke3, auth.ClientInfo{}); err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.FinishLogin(f.ctx, start.FlowID, ke3, auth.ClientInfo{})

	if !errors.Is(err, auth.ErrUnknownFlow) {
		t.Fatalf("second finish error = %v, want ErrUnknownFlow", err)
	}
}

func TestLockoutAppliesAgainAfterFirstLockExpires(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	for range lockoutAttempts {
		abandonedLogin(t, f, adminName)
	}
	f.clock.Advance(lockoutDuration + time.Minute)
	for range lockoutAttempts {
		abandonedLogin(t, f, adminName)
	}

	_, err := login(f, adminName, adminPassword)

	if !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("correct password after second lockout error = %v, want ErrInvalidCredentials", err)
	}
}
