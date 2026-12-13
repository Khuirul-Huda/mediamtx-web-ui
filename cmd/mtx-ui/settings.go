package main

import (
	"net/netip"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// settings is the configuration of one mtx-ui process after flags and environment are merged.
type settings struct {
	listen            string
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
