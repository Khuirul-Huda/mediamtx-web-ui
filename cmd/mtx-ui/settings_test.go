package main

import (
	"errors"
	"flag"
	"net/netip"
	"reflect"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// fakeEnv is a fixed environment for parseSettings.
type fakeEnv map[string]string

func (e fakeEnv) lookup(key string) (string, bool) {
	value, ok := e[key]
	return value, ok
}

// mustParse parses args with env and fails the test on any error.
func mustParse(t *testing.T, env fakeEnv, args ...string) settings {
	t.Helper()
	cfg, _, err := parseSettings(args, env.lookup, &discardWriter{})
	if err != nil {
		t.Fatalf("parseSettings(%v): %v", args, err)
	}
	return cfg
}

// discardWriter swallows help output in tests.
type discardWriter struct{}

func (*discardWriter) Write(p []byte) (int, error) { return len(p), nil }

func TestParseSettingsUsesBuiltInDefaultsWhenNothingIsGiven(t *testing.T) {
	cfg := mustParse(t, fakeEnv{})

	wantEndpoints := mtx.Endpoints{
		API:      "http://127.0.0.1:9997",
		Playback: "http://127.0.0.1:9996",
		WebRTC:   "http://127.0.0.1:8889",
		Metrics:  "http://127.0.0.1:9998",
	}
	if cfg.listen != "127.0.0.1:8080" || cfg.dataDir != "./mtx-ui-data" {
		t.Fatalf("listen/data = %q/%q, want defaults", cfg.listen, cfg.dataDir)
	}
	if got := cfg.mtxEndpoints(); got != wantEndpoints {
		t.Fatalf("mediamtx endpoints = %+v, want %+v", got, wantEndpoints)
	}
	if cfg.authMode != httpapi.AuthRequired || cfg.tlsEnabled() {
		t.Fatalf("auth mode %v, TLS %v; want sign-in required and no TLS", cfg.authMode, cfg.tlsEnabled())
	}
}

func TestParseSettingsReadsEnvironmentWhenFlagIsAbsent(t *testing.T) {
	env := fakeEnv{
		"MTXUI_LISTEN":          "0.0.0.0:9000",
		"MTXUI_DATA":            "/var/lib/mtx-ui",
		"MTXUI_MTX_API":         "http://10.0.0.5:9997",
		"MTXUI_MTX_USER":        "svc",
		"MTXUI_MTX_PASS":        "svc-pass",
		"MTXUI_TLS_SELF_SIGNED": "1",
		"MTXUI_AUTH":            "off",
	}

	cfg := mustParse(t, env)

	if cfg.listen != "0.0.0.0:9000" || cfg.dataDir != "/var/lib/mtx-ui" {
		t.Fatalf("listen/data = %q/%q, want the environment values", cfg.listen, cfg.dataDir)
	}
	if cfg.mtxAPI != "http://10.0.0.5:9997" || !cfg.tlsSelfSigned {
		t.Fatalf("mtxAPI %q, self-signed %v; want environment values", cfg.mtxAPI, cfg.tlsSelfSigned)
	}
	if cfg.mtxCreds != (mtx.Credentials{User: "svc", Pass: "svc-pass"}) {
		t.Fatalf("service credentials = %+v, want the environment pair", cfg.mtxCreds)
	}
	if cfg.authMode != httpapi.AuthDisabled {
		t.Fatalf("auth mode = %v, want disabled", cfg.authMode)
	}
}

func TestParseSettingsFlagBeatsEnvironment(t *testing.T) {
	env := fakeEnv{"MTXUI_LISTEN": "0.0.0.0:9000"}

	cfg := mustParse(t, env, "--listen", "127.0.0.1:7000")

	if cfg.listen != "127.0.0.1:7000" {
		t.Fatalf("listen = %q, want the flag value", cfg.listen)
	}
}

func TestParseSettingsRejectsServiceCredentialFlags(t *testing.T) {
	_, _, err := parseSettings([]string{"--mtx-pass", "secret"}, fakeEnv{}.lookup, &discardWriter{})

	if err == nil {
		t.Fatal("service password given as a flag was accepted; it would show in ps")
	}
}

func TestParseSettingsRejectsInvalidBooleanEnvironment(t *testing.T) {
	_, _, err := parseSettings(nil, fakeEnv{"MTXUI_TLS_SELF_SIGNED": "maybe"}.lookup, &discardWriter{})

	if err == nil {
		t.Fatal("MTXUI_TLS_SELF_SIGNED=maybe was accepted")
	}
}

func TestParseSettingsRejectsUnknownAuthValue(t *testing.T) {
	_, _, err := parseSettings([]string{"--auth", "maybe"}, fakeEnv{}.lookup, &discardWriter{})

	if err == nil {
		t.Fatal("--auth=maybe was accepted")
	}
}

func TestParseSettingsParsesCIDRLists(t *testing.T) {
	cfg := mustParse(t, fakeEnv{},
		"--trusted-proxy", "10.0.0.0/8, 192.168.1.0/24",
		"--auth-callback-from", "172.16.0.0/12")

	wantProxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("192.168.1.0/24")}
	if !reflect.DeepEqual(cfg.trustedProxies, wantProxies) {
		t.Fatalf("trusted proxies = %v, want %v", cfg.trustedProxies, wantProxies)
	}
	if len(cfg.authCallbackFrom) != 1 || cfg.authCallbackFrom[0] != netip.MustParsePrefix("172.16.0.0/12") {
		t.Fatalf("callback networks = %v, want 172.16.0.0/12", cfg.authCallbackFrom)
	}
}

func TestParseSettingsRejectsMalformedCIDR(t *testing.T) {
	cases := map[string]string{
		"bare address without prefix length": "10.0.0.1",
		"prefix length out of range":         "10.0.0.0/33",
		"not an address":                     "example/8",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := parseSettings([]string{"--trusted-proxy", value}, fakeEnv{}.lookup, &discardWriter{})

			if err == nil {
				t.Fatalf("--trusted-proxy %q was accepted", value)
			}
		})
	}
}

func TestParseSettingsReportsHelpRequestAsErrHelp(t *testing.T) {
	_, _, err := parseSettings([]string{"-h"}, fakeEnv{}.lookup, &discardWriter{})

	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("error = %v, want flag.ErrHelp", err)
	}
}

func TestParseSettingsReturnsPositionalArguments(t *testing.T) {
	_, rest, err := parseSettings([]string{"--data", "/x", "alice"}, fakeEnv{}.lookup, &discardWriter{})

	if err != nil || !reflect.DeepEqual(rest, []string{"alice"}) {
		t.Fatalf("rest = %v, err = %v; want [alice] and no error", rest, err)
	}
}
