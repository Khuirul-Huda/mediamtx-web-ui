package main

import (
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
)

// configWith returns the default settings after applying change.
func configWith(t *testing.T, change func(*settings)) settings {
	t.Helper()
	cfg := mustParse(t, fakeEnv{})
	change(&cfg)
	return cfg
}

func TestValidateAcceptsDefaultLoopbackSettings(t *testing.T) {
	cfg := configWith(t, func(*settings) {})

	if err := cfg.validate(); err != nil {
		t.Fatalf("validate() = %v, want nil", err)
	}
}

func TestValidateRejectsAuthOffOnRemoteListenWithoutOptIn(t *testing.T) {
	cases := []struct {
		name    string
		change  func(*settings)
		wantErr bool
	}{
		{"auth off on remote address is refused", func(s *settings) {
			s.listen, s.authMode = "0.0.0.0:8080", httpapi.AuthDisabled
		}, true},
		{"auth off on remote address with opt-in is allowed", func(s *settings) {
			s.listen, s.authMode, s.allowRemoteNoAuth, s.insecurePlainHTTP = "0.0.0.0:8080", httpapi.AuthDisabled, true, true
		}, false},
		{"auth off on loopback is allowed", func(s *settings) {
			s.authMode = httpapi.AuthDisabled
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := configWith(t, tc.change)

			err := cfg.validate()

			if (err != nil) != tc.wantErr {
				t.Fatalf("validate() = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRejectsPlainHTTPOnRemoteListenWithoutOptIn(t *testing.T) {
	cases := []struct {
		name    string
		change  func(*settings)
		wantErr bool
	}{
		{"plain HTTP on remote address is refused", func(s *settings) {
			s.listen = "0.0.0.0:8080"
		}, true},
		{"plain HTTP on remote address with insecure opt-in is allowed", func(s *settings) {
			s.listen, s.insecurePlainHTTP = "0.0.0.0:8080", true
		}, false},
		{"remote address with self-signed TLS needs no opt-in", func(s *settings) {
			s.listen, s.tlsSelfSigned = "0.0.0.0:8443", true
		}, false},
		{"empty host means every interface and is remote", func(s *settings) {
			s.listen = ":8080"
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := configWith(t, tc.change)

			err := cfg.validate()

			if (err != nil) != tc.wantErr {
				t.Fatalf("validate() = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRejectsIncompleteOrConflictingTLSFiles(t *testing.T) {
	cases := map[string]func(*settings){
		"certificate without key":        func(s *settings) { s.tlsCert = "/c.pem" },
		"key without certificate":        func(s *settings) { s.tlsKey = "/k.pem" },
		"self-signed together with cert": func(s *settings) { s.tlsSelfSigned, s.tlsCert, s.tlsKey = true, "/c.pem", "/k.pem" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			cfg := configWith(t, change)

			if err := cfg.validate(); err == nil {
				t.Fatal("validate() = nil, want an error")
			}
		})
	}
}

func TestValidateRejectsNonHTTPMediaMTXURLs(t *testing.T) {
	bad := []string{"ftp://127.0.0.1:9997", "127.0.0.1:9997", "http://", "not a url"}
	for _, value := range bad {
		t.Run(value, func(t *testing.T) {
			cfg := configWith(t, func(s *settings) { s.mtxAPI = value })

			if err := cfg.validate(); err == nil {
				t.Fatalf("mtxAPI %q was accepted", value)
			}
		})
	}
}

func TestValidateAcceptsHTTPSMediaMTXURL(t *testing.T) {
	cfg := configWith(t, func(s *settings) { s.mtxPlayback = "https://mediamtx.internal:9996" })

	if err := cfg.validate(); err != nil {
		t.Fatalf("validate() = %v, want nil", err)
	}
}

func TestValidateRejectsListenWithoutPort(t *testing.T) {
	cfg := configWith(t, func(s *settings) { s.listen = "localhost" })

	if err := cfg.validate(); err == nil {
		t.Fatal("listen without a port was accepted")
	}
}

func TestIsLoopbackListenRecognisesLocalAddresses(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:8080": true,
		"[::1]:8080":     true,
		"localhost:8080": true,
		"0.0.0.0:8080":   false,
		"[::]:8080":      false,
		":8080":          false,
		"10.0.0.2:8080":  false,
	}
	for listen, want := range cases {
		if got := isLoopbackListen(listen); got != want {
			t.Errorf("isLoopbackListen(%q) = %v, want %v", listen, got, want)
		}
	}
}
