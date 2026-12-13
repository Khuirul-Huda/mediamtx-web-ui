package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
)

const (
	flowTTL          = 60 * time.Second
	maxPendingFlows  = 1024
	flowExpiredAfter = 61 * time.Second
)

func TestLoginFlowExpiresAfterSixtySeconds(t *testing.T) {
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
	f.clock.Advance(flowExpiredAfter)

	_, err = f.svc.FinishLogin(f.ctx, start.FlowID, ke3, auth.ClientInfo{})

	if !errors.Is(err, auth.ErrUnknownFlow) {
		t.Fatalf("FinishLogin after %v error = %v, want ErrUnknownFlow", flowExpiredAfter, err)
	}
}

func TestStartLoginReturnsBusyWhenFlowTableIsFullUntilFlowsExpire(t *testing.T) {
	f := newFixture(t)
	_, ke1, err := opaqueclient.NewFlows().LoginStart([]byte(adminPassword))
	if err != nil {
		t.Fatal(err)
	}
	for range maxPendingFlows {
		if _, err := f.svc.StartLogin(f.ctx, "nobody", ke1); err != nil {
			t.Fatalf("StartLogin below the limit: %v", err)
		}
	}

	_, err = f.svc.StartLogin(f.ctx, "nobody", ke1)
	if !errors.Is(err, auth.ErrBusy) {
		t.Fatalf("StartLogin at the limit error = %v, want ErrBusy", err)
	}

	f.clock.Advance(flowTTL + time.Second)
	if _, err := f.svc.StartLogin(f.ctx, "nobody", ke1); err != nil {
		t.Fatalf("StartLogin after flows expired: %v", err)
	}
}
