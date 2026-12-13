package main

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// validate reports the first configuration that would expose mtx-ui unsafely or cannot work.
func (s settings) validate() error {
	checks := []func(settings) error{
		checkListen,
		checkMediaMTXURLs,
		checkTLSFiles,
		checkAuthExposure,
		checkPlainHTTPExposure,
		checkCallbackListen,
		checkHookBase,
	}
	for _, check := range checks {
		if err := check(s); err != nil {
			return err
		}
	}
	return nil
}

func checkListen(s settings) error {
	if _, _, err := net.SplitHostPort(s.listen); err != nil {
		return fmt.Errorf("--listen must be host:port, got %q", s.listen)
	}
	return nil
}

// namedURL pairs a flag name with its value for error messages.
type namedURL struct{ flag, value string }

func checkMediaMTXURLs(s settings) error {
	urls := []namedURL{
		{"--mtx-api", s.mtxAPI},
		{"--mtx-playback", s.mtxPlayback},
		{"--mtx-webrtc", s.mtxWebRTC},
		{"--mtx-metrics", s.mtxMetrics},
	}
	for _, u := range urls {
		if !isHTTPURL(u.value) {
			return fmt.Errorf("%s must be an http or https URL, got %q", u.flag, u.value)
		}
	}
	return nil
}

// isHTTPURL reports whether value is an absolute http or https URL with a host.
func isHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func checkTLSFiles(s settings) error {
	if s.tlsSelfSigned && s.tlsCert != "" {
		return errors.New("--tls-self-signed cannot be combined with --tls-cert")
	}
	if (s.tlsCert == "") != (s.tlsKey == "") {
		return errors.New("--tls-cert and --tls-key must be given together")
	}
	return nil
}

func checkAuthExposure(s settings) error {
	if s.authMode != httpapi.AuthDisabled || isLoopbackListen(s.listen) || s.allowRemoteNoAuth {
		return nil
	}
	return errors.New("--auth=off with a non-loopback --listen needs --allow-remote-without-auth")
}

func checkPlainHTTPExposure(s settings) error {
	if s.tlsEnabled() || isLoopbackListen(s.listen) || s.insecurePlainHTTP {
		return nil
	}
	return errors.New("a non-loopback --listen without TLS needs --insecure-plain-http or a TLS option")
}

// checkHookBase validates the monitoring hook base URL when one is set.
func checkHookBase(s settings) error {
	if s.hookBaseURL == "" {
		return nil
	}
	if err := monitor.ValidateHookBase(s.hookBaseURL); err != nil {
		return fmt.Errorf("--hook-base-url: %w", err)
	}
	return nil
}

// checkCallbackListen validates the callback listener, which always runs. On a network address the callback
// networks must be named, because the loopback-only default would refuse every MediaMTX call.
func checkCallbackListen(s settings) error {
	if _, _, err := net.SplitHostPort(s.callbackListen); err != nil {
		return fmt.Errorf("--callback-listen must be host:port, got %q", s.callbackListen)
	}
	if s.callbackListen == s.listen {
		return errors.New("--callback-listen must differ from --listen")
	}
	if !isLoopbackListen(s.callbackListen) && len(s.authCallbackFrom) == 0 {
		return errors.New("--callback-listen on a network address needs --auth-callback-from")
	}
	return nil
}

// isLoopbackListen reports whether listen only accepts local connections. An empty host means every interface.
func isLoopbackListen(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}
