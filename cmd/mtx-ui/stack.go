package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/notify"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
	"github.com/Khuirul-Huda/mediamtx-web-ui/web"
)

// dbFileName is the SQLite database inside the data directory.
const dbFileName = "mtx-ui.db"

// MediaMTX connection timeouts.
const (
	mtxDialTimeout           = 5 * time.Second
	mtxTLSHandshakeTimeout   = 5 * time.Second
	mtxResponseHeaderTimeout = 15 * time.Second
	mtxIdleConnTimeout       = 90 * time.Second
)

// stack is the set of long-lived components that one mtx-ui process runs.
type stack struct {
	store    *store.Store
	auth     *auth.Service
	api      *httpapi.Server
	notifier *notify.Notifier
}

// wallClock reads the system clock for the notifier.
type wallClock struct{}

// Now returns the current time.
func (wallClock) Now() time.Time { return time.Now() }

// dataAccess names the data directory and the key that opens the database in it.
type dataAccess struct {
	dir string
	box *secretbox.Box
}

// newStack opens the database and builds the HTTP layer on top of it.
func newStack(ctx context.Context, cfg settings, box *secretbox.Box) (*stack, error) {
	st, authSvc, err := openAuth(ctx, dataAccess{dir: cfg.dataDir, box: box})
	if err != nil {
		return nil, err
	}
	notifier, err := notify.New(ctx, st, wallClock{}, slog.Default())
	if err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("loading notification settings: %w", err)
	}
	apiCfg := httpapiConfig(cfg, authSvc, st)
	apiCfg.Notifier = notifier
	apiCfg.EventSinks = append(apiCfg.EventSinks, notifier)
	api, err := httpapi.New(apiCfg)
	if err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("building HTTP API: %w", err)
	}
	// The worker sends queued notifications until the process context ends.
	go notifier.Run(ctx)
	return &stack{store: st, auth: authSvc, api: api, notifier: notifier}, nil
}

// close releases the database handle.
func (s *stack) close() error {
	return s.store.Close()
}

// openAuth opens the store in the data directory and the authentication service on top of it.
func openAuth(ctx context.Context, access dataAccess) (*store.Store, *auth.Service, error) {
	st, err := store.Open(ctx, filepath.Join(access.dir, dbFileName), access.box)
	if err != nil {
		return nil, nil, fmt.Errorf("opening store: %w", err)
	}
	authSvc, err := auth.New(ctx, auth.Config{Store: st})
	if err != nil {
		_ = st.Close()
		return nil, nil, fmt.Errorf("starting authentication: %w", err)
	}
	return st, authSvc, nil
}

// httpapiConfig wires the HTTP layer to the store, the auth service and a MediaMTX client.
func httpapiConfig(cfg settings, authSvc *auth.Service, st *store.Store) httpapi.Config {
	return httpapi.Config{
		Auth:               authSvc,
		Store:              st,
		MTX:                mtx.New(cfg.mtxEndpoints(), cfg.mtxCreds, newMediaMTXClient()),
		Assets:             web.Assets,
		Version:            version,
		Mode:               cfg.authMode,
		TLS:                cfg.tlsEnabled(),
		ServiceCredentials: cfg.mtxCreds,
		AuthCallbackFrom:   cfg.authCallbackFrom,
		TrustedProxies:     cfg.trustedProxies,
		HookBaseURL:        cfg.monitorHookBase(),
	}
}

// newMediaMTXClient returns the HTTP client for MediaMTX with bounded dial, handshake and header waits.
func newMediaMTXClient() *http.Client {
	dialer := &net.Dialer{Timeout: mtxDialTimeout}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   mtxTLSHandshakeTimeout,
		ResponseHeaderTimeout: mtxResponseHeaderTimeout,
		IdleConnTimeout:       mtxIdleConnTimeout,
	}
	return &http.Client{Transport: transport, CheckRedirect: refuseRedirect}
}

// refuseRedirect hands redirects back to the caller instead of following them.
func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}
