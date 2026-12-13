package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
)

// HTTP server limits. There is no WriteTimeout because playback and the event stream are long-lived.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	idleTimeout       = 120 * time.Second
	maxHeaderBytes    = 64 << 10
	shutdownTimeout   = 10 * time.Second
	tlsDirName        = "tls"
)

// certFiles names the PEM certificate and key for HTTPS. Both are empty for plain HTTP.
type certFiles struct {
	cert string
	key  string
}

// httpListener is a bound listener with the server that serves it.
type httpListener struct {
	server *http.Server
	ln     net.Listener
	certs  certFiles
}

// serve runs mtx-ui until ctx ends, then shuts down gracefully and closes the store.
func serve(ctx context.Context, cfg settings, stderr io.Writer) error {
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	restrictUmask()
	st, err := newStack(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeStack(st, logger)
	if err := announceSetup(ctx, st, cfg, stderr); err != nil {
		return err
	}
	certs, err := serverCertificate(cfg, logger)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.listen)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", cfg.listen, err)
	}
	logStart(cfg, logger)
	serveCtx, stopServing := context.WithCancel(ctx)
	defer stopServing()
	bgDone := make(chan struct{})
	go func() {
		defer close(bgDone)
		runBackground(serveCtx, st, logger)
	}()
	listener := httpListener{server: newHTTPServer(serveCtx, st.api), ln: ln, certs: certs}
	err = serveUntilDone(serveCtx, listener, logger)
	stopServing()
	<-bgDone
	return err
}

// closeStack closes the store and logs a failure without changing the exit path.
func closeStack(st *stack, logger *slog.Logger) {
	if err := st.close(); err != nil {
		logger.Error("closing store failed", "error", err)
	}
}

// announceSetup prints the one-time setup link when no administrator exists yet.
func announceSetup(ctx context.Context, st *stack, cfg settings, stderr io.Writer) error {
	required, err := st.auth.SetupRequired(ctx)
	if err != nil {
		return fmt.Errorf("checking setup state: %w", err)
	}
	if !required {
		return nil
	}
	token, err := st.auth.NewSetupToken(ctx)
	if err != nil {
		return fmt.Errorf("creating setup token: %w", err)
	}
	fmt.Fprintf(stderr, "First run: open %s/#/setup?token=%s to create the admin account.\n", baseURL(cfg), token)
	return nil
}

// serverCertificate returns the certificate files to serve, creating a self-signed pair when asked.
func serverCertificate(cfg settings, logger *slog.Logger) (certFiles, error) {
	if !cfg.tlsSelfSigned {
		return certFiles{cert: cfg.tlsCert, key: cfg.tlsKey}, nil
	}
	material, err := ensureSelfSigned(filepath.Join(cfg.dataDir, tlsDirName), listenHostOf(cfg.listen), time.Now())
	if err != nil {
		return certFiles{}, fmt.Errorf("preparing self-signed certificate: %w", err)
	}
	logger.Info("self-signed certificate ready", "sha256", material.Fingerprint, "cert", material.CertFile)
	return certFiles{cert: material.CertFile, key: material.KeyFile}, nil
}

// logStart writes the startup line and warns when plain HTTP is exposed beyond loopback.
func logStart(cfg settings, logger *slog.Logger) {
	logger.Info("mtx-ui starting",
		"listen", baseURL(cfg),
		"auth", authModeName(cfg.authMode),
		"mediamtx_api", cfg.mtxAPI,
		"version", version)
	if !isLoopbackListen(cfg.listen) && !cfg.tlsEnabled() {
		logger.Warn("serving plain HTTP on a non-loopback address; sign-in data is not encrypted", "listen", cfg.listen)
	}
}

// serveUntilDone serves until ctx ends or the listener fails, then drains connections.
func serveUntilDone(ctx context.Context, hl httpListener, logger *slog.Logger) error {
	errs := make(chan error, 1)
	go func() { errs <- hl.serve() }()
	select {
	case err := <-errs:
		return fmt.Errorf("serving HTTP: %w", err)
	case <-ctx.Done():
	}
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := hl.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down HTTP: %w", err)
	}
	if err := <-errs; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving HTTP: %w", err)
	}
	return nil
}

// serve starts HTTP or HTTPS on the listener and returns when the server stops.
func (hl httpListener) serve() error {
	if hl.certs.cert == "" {
		return hl.server.Serve(hl.ln)
	}
	return hl.server.ServeTLS(hl.ln, hl.certs.cert, hl.certs.key)
}

// newHTTPServer builds the server with the protocol limits. Request contexts end when ctx ends,
// so streams close at shutdown.
func newHTTPServer(ctx context.Context, api *httpapi.Server) *http.Server {
	return &http.Server{
		Handler:           api,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		TLSConfig:         tlsServerConfig(),
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
}

// baseURL is the scheme and address users type into a browser, for example https://localhost:8443.
func baseURL(cfg settings) string {
	host, port, err := net.SplitHostPort(cfg.listen)
	if err != nil {
		return schemeOf(cfg) + "://" + cfg.listen
	}
	if host == "" {
		host = "localhost"
	}
	return schemeOf(cfg) + "://" + net.JoinHostPort(host, port)
}

func schemeOf(cfg settings) string {
	if cfg.tlsEnabled() {
		return "https"
	}
	return "http"
}

// listenHostOf returns the host part of the listen address, or "" when it cannot be read.
func listenHostOf(listen string) string {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return ""
	}
	return host
}

// authModeName describes the auth mode for the startup log.
func authModeName(mode httpapi.AuthMode) string {
	if mode == httpapi.AuthDisabled {
		return "disabled"
	}
	return "required"
}
