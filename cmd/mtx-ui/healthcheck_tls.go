package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
)

// healthClient returns a client that verifies the server certificate. It never skips verification.
func healthClient(cfg settings) (*http.Client, error) {
	if !cfg.tlsEnabled() {
		return &http.Client{}, nil
	}
	certPath, err := trustedCertPath(cfg)
	if err != nil {
		return nil, err
	}
	pemData, err := os.ReadFile(certPath)
	if err != nil {
		return nil, fmt.Errorf("reading certificate for the health check: %w", err)
	}
	roots, err := trustPool(cfg, pemData)
	if err != nil {
		return nil, err
	}
	tlsConf := &tls.Config{
		MinVersion: tls.VersionTLS13,
		RootCAs:    roots,
		ServerName: serverNameFor(cfg, pemData),
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: tlsConf}}, nil
}

// trustedCertPath is the certificate the server presents: the generated one, or the --tls-cert file.
func trustedCertPath(cfg settings) (string, error) {
	if cfg.tlsSelfSigned {
		return filepath.Join(cfg.dataDir, tlsDirName, selfSignedCertName), nil
	}
	if cfg.tlsCert == "" {
		return "", errors.New("no certificate to verify the health check against")
	}
	return cfg.tlsCert, nil
}

// trustPool holds the certificate itself for a self-signed server, and the system roots plus the
// certificate for a --tls-cert server.
func trustPool(cfg settings, pemData []byte) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	if !cfg.tlsSelfSigned {
		if system, err := x509.SystemCertPool(); err == nil {
			pool = system
		}
	}
	if !pool.AppendCertsFromPEM(pemData) {
		return nil, errors.New("no certificate found for the health check")
	}
	return pool, nil
}

// serverNameFor returns the name the certificate must match. When the check dials an IP address,
// it verifies against the certificate's own first DNS name, since an IP is not in a public certificate.
// An empty result means the dialed host is verified as usual.
func serverNameFor(cfg settings, pemData []byte) string {
	if net.ParseIP(probeHostOf(cfg)) == nil {
		return ""
	}
	block, _ := pem.Decode(pemData)
	if block == nil {
		return ""
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil || len(cert.DNSNames) == 0 {
		return ""
	}
	return cert.DNSNames[0]
}

// probeHostOf is the host part of healthURL.
func probeHostOf(cfg settings) string {
	host, _, err := net.SplitHostPort(cfg.listen)
	if err != nil {
		return ""
	}
	return probeHost(host)
}
