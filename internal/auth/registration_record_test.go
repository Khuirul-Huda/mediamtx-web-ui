package auth_test

import (
	"errors"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
)

func TestFinishRegistrationWithUndecodableRecordReturnsErrBadRecord(t *testing.T) {
	f := newFixture(t)
	token := mustSetupToken(t, f)
	_, request, err := opaqueclient.NewFlows().RegistrationStart([]byte(adminPassword))
	if err != nil {
		t.Fatal(err)
	}
	start, err := f.svc.StartSetup(f.ctx, token, adminName, request)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.FinishRegistration(f.ctx, start.FlowID, []byte("not a registration record"))

	if !errors.Is(err, auth.ErrBadRecord) {
		t.Fatalf("FinishRegistration error = %v, want ErrBadRecord", err)
	}
}
