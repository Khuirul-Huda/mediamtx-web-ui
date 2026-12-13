package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestSetupCreatesAdminAndClosesSetup(t *testing.T) {
	f := newFixture(t)
	token := mustSetupToken(t, f)
	before, err := f.svc.SetupRequired(f.ctx)
	if err != nil {
		t.Fatal(err)
	}

	principal := completeSetup(t, f, token)

	after, err := f.svc.SetupRequired(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !before || after {
		t.Fatalf("SetupRequired before=%v after=%v, want true then false", before, after)
	}
	if principal.Name != adminName || principal.Role != store.RoleAdmin {
		t.Fatalf("principal = %+v, want admin named %q", principal, adminName)
	}
}

func TestSetupTokenIsRejectedOnceAdminExists(t *testing.T) {
	f := newFixture(t)
	token := mustSetupToken(t, f)
	completeSetup(t, f, token)

	_, err := f.svc.NewSetupToken(f.ctx)
	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("NewSetupToken error = %v, want ErrBadToken", err)
	}
	_, err = f.svc.StartSetup(f.ctx, token, "second", nil)
	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("StartSetup with old token error = %v, want ErrBadToken", err)
	}
}

func TestStartSetupWithWrongTokenReturnsBadToken(t *testing.T) {
	f := newFixture(t)
	mustSetupToken(t, f)

	_, err := f.svc.StartSetup(f.ctx, "not-the-setup-token", adminName, nil)

	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("error = %v, want ErrBadToken", err)
	}
}

func TestNewSetupTokenReplacesEarlierToken(t *testing.T) {
	f := newFixture(t)
	first := mustSetupToken(t, f)
	second := mustSetupToken(t, f)

	_, err := f.svc.StartSetup(f.ctx, first, adminName, nil)
	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("first token error = %v, want ErrBadToken", err)
	}
	completeSetup(t, f, second)
}

func TestStartSetupRejectsBadUsername(t *testing.T) {
	cases := map[string]string{
		"uppercase":    "Root",
		"empty":        "",
		"leading dash": "-root",
		"space":        "a b",
		"too long":     strings.Repeat("a", 33),
	}
	for name, username := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			token := mustSetupToken(t, f)

			_, err := f.svc.StartSetup(f.ctx, token, username, nil)

			if !errors.Is(err, auth.ErrBadUsername) {
				t.Fatalf("error = %v, want ErrBadUsername", err)
			}
		})
	}
}

// flakyStore is a store whose record writes can be made to fail.
type flakyStore struct {
	*store.Store
	failRecordWrites bool
}

var errRecordWrite = errors.New("record write failed")

func (s *flakyStore) SetUserRecord(ctx context.Context, id int64, record []byte) error {
	if s.failRecordWrites {
		return errRecordWrite
	}
	return s.Store.SetUserRecord(ctx, id, record)
}

func TestFailedAdminRecordWriteRemovesUserAndAllowsRetry(t *testing.T) {
	f := newFixture(t)
	flaky := &flakyStore{Store: f.db, failRecordWrites: true}
	svc, err := auth.New(f.ctx, auth.Config{Store: flaky, Clock: f.clock})
	if err != nil {
		t.Fatal(err)
	}
	token, err := svc.NewSetupToken(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	begin := func(request []byte) (auth.RegistrationStart, error) {
		return svc.StartSetup(f.ctx, token, adminName, request)
	}
	flowID, record := register(t, begin, credentials{adminName, adminPassword})

	_, err = svc.FinishRegistration(f.ctx, flowID, record)

	if !errors.Is(err, errRecordWrite) {
		t.Fatalf("FinishRegistration error = %v, want wrapped errRecordWrite", err)
	}
	if _, err := f.db.UserByName(f.ctx, adminName); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unfinished admin still stored, error = %v", err)
	}

	flaky.failRecordWrites = false
	completeSetupWith(t, f, svc, token)
}
