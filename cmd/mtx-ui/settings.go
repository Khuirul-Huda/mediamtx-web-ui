package main

import (
	"net/netip"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// settings is the configuration of one mtx-ui process after flags and environment are merged.
type settings struct {
	listen            string
	callbackListen    string
	hookBaseURL       string // --hook-base-url or MTXUI_HOOK_BASE_URL; empty means the callback listener
	dataDir           string
	mtxAPI            string
	mtxPlayback       string
	mtxWebRTC         string
	mtxMetrics        string
	mtxCreds          mtx.Credentials
	tlsCert           string
	tlsKey            string
	tlsSelfSigned     bool
	authMode          httpapi.AuthMode
	allowRemoteNoAuth bool
	insecurePlainHTTP bool
	trustedProxies    []netip.Prefix
	authCallbackFrom  []netip.Prefix
	secretKeyFile     string // --secret-key-file or MTXUI_SECRET_KEY_FILE
	secretKeyInline   string // MTXUI_SECRET_KEY, the base64 key itself
}

// monitorHookBase returns the base URL that MediaMTX's monitoring hooks post to. It defaults to the callback listener.
func (s settings) monitorHookBase() string {
	if s.hookBaseURL != "" {
		return s.hookBaseURL
	}
	return "http://" + s.callbackListen
}

// tlsEnabled reports whether the listener serves HTTPS.
func (s settings) tlsEnabled() bool {
	return s.tlsCert != "" || s.tlsSelfSigned
}

// mtxEndpoints returns the MediaMTX server base URLs.
func (s settings) mtxEndpoints() mtx.Endpoints {
	return mtx.Endpoints{
		API:      s.mtxAPI,
		Playback: s.mtxPlayback,
		WebRTC:   s.mtxWebRTC,
		Metrics:  s.mtxMetrics,
	}
}
