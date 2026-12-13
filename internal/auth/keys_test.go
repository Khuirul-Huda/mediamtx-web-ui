package auth_test

import (
	"context"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
)

func TestRecordMadeWithFirstServiceLogsInWithSecond(t *testing.T) {
	f := newFixture(t)
	completeSetup(t, f, mustSetupToken(t, f))
	restarted := f
	restarted.svc = f.newService(t)

	result, err := login(restarted, adminName, adminPassword)

	if err != nil {
		t.Fatalf("login with restarted service: %v", err)
	}
	if result.Principal.Name != adminName {
		t.Fatalf("principal = %+v, want %q", result.Principal, adminName)
	}
}

func TestNewWithoutStoreReturnsError(t *testing.T) {
	_, err := auth.New(context.Background(), auth.Config{})
	if err == nil {
		t.Fatal("New with nil Store returned nil error")
	}
}
