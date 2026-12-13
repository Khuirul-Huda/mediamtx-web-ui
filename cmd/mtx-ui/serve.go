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

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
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
func serve(ctx context.Context, cfg settings, box *secretbox.Box, stderr io.Writer) error {
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	restrictUmask()
	lock, err := lockDataDir(cfg.dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.release() }()
	st, err := newStack(ctx, cfg, box)
	if err != nil {
		return err
	}
	defer closeStack(st, logger)
	if cfg.keyFromDataDir() {
		logger.Info("secret key kept next to the database; a key file elsewhere (for example a Docker secret) is stronger",
			"path", filepath.Join(cfg.dataDir, secretKeyFileName))
	}
	if err := announceSetup(ctx, st, cfg, stderr); err != nil {
		return err
	}
	certs, err := serverCertificate(cfg, logger)
	if err != nil {
		return err
	}
	serveCtx, stopServing := context.WithCancel(ctx)
	defer stopServing()
	listeners, err := bindListeners(serveCtx, cfg, certs, st.api)
	if err != nil {
		return err
	}
	// MediaMTX answers its API only after mtx-ui's callback listener is bound, so check after binding.
	logMediaMTXVersion(serveCtx, cfg, logger)
	logStart(cfg, logger)
	bgDone := make(chan struct{})
	go func() {
		defer close(bgDone)
		runBackground(serveCtx, st, logger)
	}()
	err = serveUntilDone(serveCtx, listeners, logger)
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
	if cfg.callbackListen != "" {
		logger.Info("MediaMTX callbacks also served on their own listener", "callback_listen", cfg.callbackListen)
	}
	if !isLoopbackListen(cfg.listen) && !cfg.tlsEnabled() {
		logger.Warn("serving plain HTTP on a non-loopback address; sign-in data is not encrypted", "listen", cfg.listen)
	}
}

// serveUntilDone serves every listener until ctx ends or one fails, then drains all of them.
func serveUntilDone(ctx context.Context, listeners []httpListener, logger *slog.Logger) error {
	errs := make(chan error, len(listeners))
	for _, hl := range listeners {
		go func() { errs <- hl.serve() }()
	}
	pending := len(listeners)
	var result error
	select {
	case err := <-errs:
		result = fmt.Errorf("serving HTTP: %w", err)
		pending--
	case <-ctx.Done():
		logger.Info("shutting down")
	}
	if err := shutdownListeners(listeners); err != nil && result == nil {
		result = err
	}
	for ; pending > 0; pending-- {
		if err := <-errs; !errors.Is(err, http.ErrServerClosed) && result == nil {
			result = fmt.Errorf("serving HTTP: %w", err)
		}
	}
	return result
}

// shutdownListeners stops accepting requests and waits for in-flight ones, within shutdownTimeout.
func shutdownListeners(listeners []httpListener) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	for _, hl := range listeners {
		if err := hl.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutting down HTTP: %w", err)
		}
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
func newHTTPServer(ctx context.Context, handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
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
