package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Names and lifetimes of the generated self-signed certificate.
const (
	selfSignedCertName    = "self-signed.crt"
	selfSignedKeyName     = "self-signed.key"
	selfSignedValidity    = 397 * 24 * time.Hour
	selfSignedRenewBefore = 30 * 24 * time.Hour
	selfSignedClockSkew   = time.Hour
	selfSignedDirMode     = 0o700
	selfSignedKeyMode     = 0o600
	selfSignedCertMode    = 0o644
	certSerialBits        = 128
)

// selfSignedMaterial is the generated certificate on disk and its SHA-256 fingerprint.
type selfSignedMaterial struct {
	CertFile    string
	KeyFile     string
	Fingerprint string
}

// ensureSelfSigned returns a self-signed certificate under dir, reusing the stored one
// while it is valid for more than 30 days and still covers the listen host.
func ensureSelfSigned(dir, listenHost string, now time.Time) (selfSignedMaterial, error) {
	if err := os.MkdirAll(dir, selfSignedDirMode); err != nil {
		return selfSignedMaterial{}, fmt.Errorf("creating TLS directory: %w", err)
	}
	if err := os.Chmod(dir, selfSignedDirMode); err != nil {
		return selfSignedMaterial{}, fmt.Errorf("restricting TLS directory: %w", err)
	}
	files := selfSignedMaterial{
		CertFile: filepath.Join(dir, selfSignedCertName),
		KeyFile:  filepath.Join(dir, selfSignedKeyName),
	}
	if leaf, ok := reusableCertificate(files, listenHost, now); ok {
		files.Fingerprint = fingerprintOf(leaf)
		return files, nil
	}
	leaf, err := generateSelfSigned(files, listenHost, now)
	if err != nil {
		return selfSignedMaterial{}, err
	}
	files.Fingerprint = fingerprintOf(leaf)
	return files, nil
}

// reusableCertificate loads the stored pair when it is still good for the listen host and not near expiry.
func reusableCertificate(files selfSignedMaterial, listenHost string, now time.Time) (*x509.Certificate, bool) {
	pair, err := tls.LoadX509KeyPair(files.CertFile, files.KeyFile)
	if err != nil {
		return nil, false
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, false
	}
	if !leaf.NotAfter.After(now.Add(selfSignedRenewBefore)) {
		return nil, false
	}
	for _, host := range certificateHosts(listenHost) {
		if leaf.VerifyHostname(host) != nil {
			return nil, false
		}
	}
	return leaf, true
}

// generateSelfSigned writes a new ECDSA P-256 certificate and key and returns the parsed certificate.
func generateSelfSigned(files selfSignedMaterial, listenHost string, now time.Time) (*x509.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating TLS key: %w", err)
	}
	template, err := certificateTemplate(listenHost, now)
	if err != nil {
		return nil, err
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("signing certificate: %w", err)
	}
	if err := writeKey(files.KeyFile, key); err != nil {
		return nil, err
	}
	if err := writeCertificate(files.CertFile, der); err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parsing new certificate: %w", err)
	}
	return leaf, nil
}

// certificateTemplate describes a server certificate valid for the local names and the listen host.
func certificateTemplate(listenHost string, now time.Time) (*x509.Certificate, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), certSerialBits))
	if err != nil {
		return nil, fmt.Errorf("choosing certificate serial: %w", err)
	}
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "mtx-ui"},
		NotBefore:    now.Add(-selfSignedClockSkew),
		NotAfter:     now.Add(selfSignedValidity),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	for _, host := range certificateHosts(listenHost) {
		if ip := net.ParseIP(host); ip != nil {
			template.IPAddresses = append(template.IPAddresses, ip)
		} else {
			template.DNSNames = append(template.DNSNames, host)
		}
	}
	return template, nil
}

// certificateHosts lists the local names every certificate covers, plus the listen host when it names one.
func certificateHosts(listenHost string) []string {
	hosts := []string{"localhost", "127.0.0.1", "::1"}
	if listenHost == "" || listenHost == "localhost" || listenHost == "127.0.0.1" || listenHost == "::1" {
		return hosts
	}
	return append(hosts, listenHost)
}

// writeKey stores the private key PEM with owner-only permissions.
func writeKey(path string, key *ecdsa.PrivateKey) error {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return fmt.Errorf("encoding TLS key: %w", err)
	}
	return writePEM(pemFile{path: path, blockType: "EC PRIVATE KEY", mode: selfSignedKeyMode}, der)
}

// writeCertificate stores the certificate PEM.
func writeCertificate(path string, der []byte) error {
	return writePEM(pemFile{path: path, blockType: "CERTIFICATE", mode: selfSignedCertMode}, der)
}

// pemFile names where one PEM block is written, its block type and its file mode.
type pemFile struct {
	path      string
	blockType string
	mode      os.FileMode
}

// writePEM writes one PEM block and sets its mode even when the file already existed.
func writePEM(file pemFile, der []byte) error {
	data := pem.EncodeToMemory(&pem.Block{Type: file.blockType, Bytes: der})
	if err := os.WriteFile(file.path, data, file.mode); err != nil {
		return fmt.Errorf("writing %s: %w", filepath.Base(file.path), err)
	}
	if err := os.Chmod(file.path, file.mode); err != nil {
		return fmt.Errorf("restricting %s: %w", filepath.Base(file.path), err)
	}
	return nil
}

// fingerprintOf returns the SHA-256 of the certificate as upper-case hex pairs joined by colons.
func fingerprintOf(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}
