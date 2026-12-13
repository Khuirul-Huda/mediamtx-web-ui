package main

import (
	"net/netip"
	"testing"
)

// callbackNetwork is a private network allowed to call the callbacks when the callback listener is public.
var callbackNetwork = netip.MustParsePrefix("10.0.0.0/8")

func TestValidateRejectsNonLoopbackCallbackListenWithoutCallbackFrom(t *testing.T) {
	cfg := configWith(t, func(s *settings) { s.callbackListen = ":9000" })

	if err := cfg.validate(); err == nil {
		t.Fatal("validate accepted a non-loopback --callback-listen without --auth-callback-from")
	}
}

func TestValidateAcceptsNonLoopbackCallbackListenWithCallbackFrom(t *testing.T) {
	cfg := configWith(t, func(s *settings) {
		s.callbackListen = ":9000"
		s.authCallbackFrom = []netip.Prefix{callbackNetwork}
	})

	if err := cfg.validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestValidateAcceptsLoopbackCallbackListenWithoutCallbackFrom(t *testing.T) {
	cfg := configWith(t, func(s *settings) { s.callbackListen = "127.0.0.1:9000" })

	if err := cfg.validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestValidateRejectsCallbackListenEqualToMainListen(t *testing.T) {
	cfg := configWith(t, func(s *settings) {
		s.callbackListen = s.listen
	})

	if err := cfg.validate(); err == nil {
		t.Fatal("validate accepted the same address for --listen and --callback-listen")
	}
}

func TestValidateRejectsCallbackListenWithoutPort(t *testing.T) {
	cfg := configWith(t, func(s *settings) { s.callbackListen = "9000" })

	if err := cfg.validate(); err == nil {
		t.Fatal("validate accepted --callback-listen without host:port")
	}
}

func TestParseSettingsDefaultsCallbackListenToLoopback9180(t *testing.T) {
	cfg := mustParse(t, fakeEnv{})

	if cfg.callbackListen != "127.0.0.1:9180" {
		t.Fatalf("callbackListen = %q, want 127.0.0.1:9180", cfg.callbackListen)
	}
}
