package auth_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"path/filepath"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	adminName       = "root"
	adminPassword   = "correct horse battery staple"
	wrongPassword   = "guessed wrong"
	bobPassword     = "bob's own passphrase"
	newPassword     = "a brand new passphrase"
	testIP          = "192.0.2.10"
	testUserAgent   = "auth-test"
	lockoutAttempts = 5
	authTestKeyByte = 9
	authTestKeyLen  = 32
)

var epoch = time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)

// fakeClock is a Clock that moves only when a test advances it.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// fixture bundles a database in a temporary directory, a fake clock and a service.
type fixture struct {
	ctx   context.Context
	db    *store.Store
	clock *fakeClock
	svc   *auth.Service
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "mtx.db"), testSecretBox(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	f := fixture{ctx: ctx, db: db, clock: &fakeClock{now: epoch}}
	f.svc = f.newService(t)
	return f
}

// testSecretBox returns the sealing box every auth test database uses.
func testSecretBox(t *testing.T) *secretbox.Box {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{authTestKeyByte}, authTestKeyLen))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

// newService starts another Service on the same database, as a restart would.
func (f fixture) newService(t *testing.T) *auth.Service {
	t.Helper()
	svc, err := auth.New(f.ctx, auth.Config{Store: f.db, Clock: f.clock})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

// sha256Of returns the SHA-256 of s, the form in which tokens are stored.
func sha256Of(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}

// mustSetupToken asks the service for a setup token and fails the test on error.
func mustSetupToken(t *testing.T, f fixture) string {
	t.Helper()
	token, err := f.svc.NewSetupToken(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// credentials is the account a browser registers.
type credentials struct {
	username string
	password string
}

// newUser describes a user that an admin creates and that then enrolls.
type newUser struct {
	credentials
	role store.Role
}

// register plays the browser side of a registration. begin sends the request to
// the server and returns its flow. It returns the flow id and the record to finish with.
func register(t *testing.T, begin func([]byte) (auth.RegistrationStart, error), who credentials) (string, []byte) {
	t.Helper()
	flows := opaqueclient.NewFlows()
	handle, request, err := flows.RegistrationStart([]byte(who.password))
	if err != nil {
		t.Fatal(err)
	}
	start, err := begin(request)
	if err != nil {
		t.Fatal(err)
	}
	record, err := flows.RegistrationFinish(handle, start.Response, who.username)
	if err != nil {
		t.Fatal(err)
	}
	return start.FlowID, record
}

// completeSetup creates the first admin with setupToken and returns the admin's principal.
func completeSetup(t *testing.T, f fixture, setupToken string) auth.Principal {
	t.Helper()
	return completeSetupWith(t, f, f.svc, setupToken)
}

// completeSetupWith is completeSetup for a specific service rather than the fixture's own.
func completeSetupWith(t *testing.T, f fixture, svc *auth.Service, setupToken string) auth.Principal {
	t.Helper()
	begin := func(request []byte) (auth.RegistrationStart, error) {
		return svc.StartSetup(f.ctx, setupToken, adminName, request)
	}
	flowID, record := register(t, begin, credentials{adminName, adminPassword})
	principal, err := svc.FinishRegistration(f.ctx, flowID, record)
	if err != nil {
		t.Fatal(err)
	}
	return principal
}

// beginEnrollment returns the registration start for the enrollment token.
func beginEnrollment(f fixture, token string) func([]byte) (auth.RegistrationStart, error) {
	return func(request []byte) (auth.RegistrationStart, error) {
		start, _, err := f.svc.StartEnrollment(f.ctx, token, request)
		return start, err
	}
}

// enroll creates the user, completes its enrollment with its password and
// returns the user's principal.
func enroll(t *testing.T, f fixture, user newUser) auth.Principal {
	t.Helper()
	_, token, err := f.svc.CreateUser(f.ctx, user.username, user.role)
	if err != nil {
		t.Fatal(err)
	}
	flowID, record := register(t, beginEnrollment(f, token), user.credentials)
	principal, err := f.svc.FinishRegistration(f.ctx, flowID, record)
	if err != nil {
		t.Fatal(err)
	}
	return principal
}

// login plays the browser side of a login and returns the server's result, or the
// error that stopped the browser or the server first.
func login(f fixture, username, password string) (auth.Login, error) {
	flows := opaqueclient.NewFlows()
	handle, ke1, err := flows.LoginStart([]byte(password))
	if err != nil {
		return auth.Login{}, err
	}
	start, err := f.svc.StartLogin(f.ctx, username, ke1)
	if err != nil {
		return auth.Login{}, err
	}
	ke3, err := flows.LoginFinish(handle, start.KE2, username)
	if err != nil {
		return auth.Login{}, err
	}
	return f.svc.FinishLogin(f.ctx, start.FlowID, ke3, auth.ClientInfo{IP: testIP, UserAgent: testUserAgent})
}

// abandonedLogin starts a login with the wrong password and never finishes it,
// as a browser that closes early would.
func abandonedLogin(t *testing.T, f fixture, username string) {
	t.Helper()
	_, ke1, err := opaqueclient.NewFlows().LoginStart([]byte(wrongPassword))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.StartLogin(f.ctx, username, ke1); err != nil {
		t.Fatal(err)
	}
}

// userNamed loads a user row directly from the database.
func userNamed(t *testing.T, f fixture, name string) store.User {
	t.Helper()
	user, err := f.db.UserByName(f.ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	return user
}
