package main

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

var fingerprintPattern = regexp.MustCompile(`^([0-9A-F]{2}:){31}[0-9A-F]{2}$`)

// testNow is a fixed clock for certificate tests.
var testNow = time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

// leafOf loads the certificate that ensureSelfSigned wrote.
func leafOf(t *testing.T, material selfSignedMaterial) *x509.Certificate {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(material.CertFile, material.KeyFile)
	if err != nil {
		t.Fatalf("loading written pair: %v", err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatalf("parsing certificate: %v", err)
	}
	return leaf
}

func TestEnsureSelfSignedCreatesPrivateFilesAndCoversLocalNames(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tls")

	material, err := ensureSelfSigned(dir, "127.0.0.1", testNow)

	if err != nil {
		t.Fatalf("ensureSelfSigned: %v", err)
	}
	assertMode(t, dir, 0o700)
	assertMode(t, material.KeyFile, 0o600)
	leaf := leafOf(t, material)
	if err := leaf.VerifyHostname("localhost"); err != nil {
		t.Errorf("certificate does not cover localhost: %v", err)
	}
	if err := leaf.VerifyHostname("::1"); err != nil {
		t.Errorf("certificate does not cover ::1: %v", err)
	}
}

func TestEnsureSelfSignedValidityIs397Days(t *testing.T) {
	material, err := ensureSelfSigned(t.TempDir(), "127.0.0.1", testNow)
	if err != nil {
		t.Fatalf("ensureSelfSigned: %v", err)
	}

	validity := leafOf(t, material).NotAfter.Sub(testNow)

	if validity != 397*24*time.Hour {
		t.Fatalf("validity = %v, want 397 days", validity)
	}
}

func TestEnsureSelfSignedReusesCertificateWhileValid(t *testing.T) {
	dir := t.TempDir()
	first, err := ensureSelfSigned(dir, "127.0.0.1", testNow)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}

	second, err := ensureSelfSigned(dir, "127.0.0.1", testNow.Add(24*time.Hour))

	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if second.Fingerprint != first.Fingerprint {
		t.Fatal("certificate was regenerated although it was valid for more than 30 days")
	}
}

func TestEnsureSelfSignedRegeneratesWhenExpiringWithin30Days(t *testing.T) {
	dir := t.TempDir()
	first, err := ensureSelfSigned(dir, "127.0.0.1", testNow)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	// 397 days minus 29 leaves 29 days of validity, inside the 30-day renewal window.
	nearExpiry := testNow.Add((397 - 29) * 24 * time.Hour)

	second, err := ensureSelfSigned(dir, "127.0.0.1", nearExpiry)

	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if second.Fingerprint == first.Fingerprint {
		t.Fatal("certificate was reused with 29 days left; it should be regenerated")
	}
}

func TestEnsureSelfSignedRegeneratesWhenListenHostIsNotCovered(t *testing.T) {
	dir := t.TempDir()
	first, err := ensureSelfSigned(dir, "127.0.0.1", testNow)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}

	second, err := ensureSelfSigned(dir, "192.0.2.7", testNow)

	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if second.Fingerprint == first.Fingerprint {
		t.Fatal("certificate without the new listen address was reused")
	}
	if err := leafOf(t, second).VerifyHostname("192.0.2.7"); err != nil {
		t.Fatalf("regenerated certificate does not cover the listen address: %v", err)
	}
}

func TestFingerprintIsColonSeparatedUpperHexOfSHA256(t *testing.T) {
	material, err := ensureSelfSigned(t.TempDir(), "127.0.0.1", testNow)
	if err != nil {
		t.Fatalf("ensureSelfSigned: %v", err)
	}

	if !fingerprintPattern.MatchString(material.Fingerprint) {
		t.Fatalf("fingerprint %q is not 32 colon-separated upper-case hex bytes", material.Fingerprint)
	}
}

// assertMode fails when path does not have exactly the wanted permission bits.
func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("%s mode = %o, want %o", path, got, want)
	}
}
