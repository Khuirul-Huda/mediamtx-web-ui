package auth_test

import (
	"errors"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestRotatedStreamTokenInvalidatesOldToken(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))
	oldToken, err := f.svc.RotateStreamToken(f.ctx, admin.UserID)
	if err != nil {
		t.Fatal(err)
	}

	newToken, err := f.svc.RotateStreamToken(f.ctx, admin.UserID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.StreamTokenUser(f.ctx, oldToken); !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("old stream token error = %v, want ErrBadToken", err)
	}
	user, err := f.svc.StreamTokenUser(f.ctx, newToken)
	if err != nil || user.Name != adminName {
		t.Fatalf("new stream token user = %q, %v", user.Name, err)
	}
}

func TestStreamTokenIsStoredAsHash(t *testing.T) {
	f := newFixture(t)
	admin := completeSetup(t, f, mustSetupToken(t, f))
	token, err := f.svc.RotateStreamToken(f.ctx, admin.UserID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.db.StreamTokenUser(f.ctx, sha256Of(token)); err != nil {
		t.Fatalf("token not found under its SHA-256: %v", err)
	}
	_, err = f.db.StreamTokenUser(f.ctx, []byte(token))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("token found under raw value, error = %v", err)
	}
}

func TestStreamTokenOfDisabledUserIsRejected(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	bob := enroll(t, f, newUser{credentials{"bob", bobPassword}, store.RoleViewer})
	token, err := f.svc.RotateStreamToken(f.ctx, bob.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Disable(f.ctx, bob.UserID); err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.StreamTokenUser(f.ctx, token)

	if !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("StreamTokenUser for disabled user error = %v, want ErrBadToken", err)
	}
}
