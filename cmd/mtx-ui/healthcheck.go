package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"time"
)

// Health check settings. The check is meant for a Docker HEALTHCHECK in an image without curl.
const (
	healthcheckTimeout = 3 * time.Second
	healthPath         = "/api/v1/health"
	loopbackHost       = "127.0.0.1"
)

// runHealthcheck calls the local health endpoint with the same settings as serve and exits 0 when it answers 200.
func runHealthcheck(ctx context.Context, args []string, stderr io.Writer) int {
	cfg, positional, err := parseSettings(args, os.LookupEnv, stderr)
	if err != nil {
		return reportUsage(stderr, err)
	}
	if len(positional) > 0 {
		fmt.Fprintf(stderr, "mtx-ui: unexpected argument %q\n", positional[0])
		return exitUsage
	}
	if err := checkHealth(ctx, cfg); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: healthcheck failed: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// checkHealth returns nil when the local mtx-ui answers 200 on its health endpoint in time.
func checkHealth(ctx context.Context, cfg settings) error {
	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	client, err := healthClient(cfg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL(cfg), nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health endpoint answered %d", resp.StatusCode)
	}
	return nil
}

// healthURL is the health endpoint on this machine, over HTTPS when TLS is configured.
func healthURL(cfg settings) string {
	host, port, err := net.SplitHostPort(cfg.listen)
	if err != nil {
		return schemeOf(cfg) + "://" + cfg.listen + healthPath
	}
	return schemeOf(cfg) + "://" + net.JoinHostPort(probeHost(host), port) + healthPath
}

// probeHost is the address the check dials. A listener on every interface is reached through loopback.
func probeHost(host string) string {
	if host == "" {
		return loopbackHost
	}
	addr, err := netip.ParseAddr(host)
	if err == nil && addr.IsUnspecified() {
		return loopbackHost
	}
	return host
}
