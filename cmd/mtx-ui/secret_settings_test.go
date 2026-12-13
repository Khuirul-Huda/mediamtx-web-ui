package main

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	testPasswordText = "service-password"
	testKeyText      = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
)

// writeTestFile writes content to a file in a fresh temporary directory and returns its path.
func writeTestFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	return path
}

func TestParseSettingsReadsSecretKeyFileFromEnvironment(t *testing.T) {
	keyPath := writeTestFile(t, "key", testKeyText)

	cfg := mustParse(t, fakeEnv{envSecretKeyFile: keyPath})

	if cfg.secretKeyFile != keyPath {
		t.Fatalf("secretKeyFile = %q, want %q", cfg.secretKeyFile, keyPath)
	}
}

func TestParseSettingsFlagBeatsEnvironmentForSecretKeyFile(t *testing.T) {
	flagPath := writeTestFile(t, "flag.key", testKeyText)

	cfg := mustParse(t, fakeEnv{envSecretKeyFile: "/nowhere/env.key"}, "--secret-key-file", flagPath)

	if cfg.secretKeyFile != flagPath {
		t.Fatalf("secretKeyFile = %q, want the flag value %q", cfg.secretKeyFile, flagPath)
	}
}

func TestParseSettingsReadsInlineSecretKeyFromEnvironment(t *testing.T) {
	cfg := mustParse(t, fakeEnv{envSecretKey: testKeyText})

	if cfg.secretKeyInline != testKeyText {
		t.Fatalf("secretKeyInline = %q, want the environment value", cfg.secretKeyInline)
	}
}

func TestParseSettingsReadsMTXPasswordFromFileWithOneTrailingNewlineTrimmed(t *testing.T) {
	passPath := writeTestFile(t, "pass", testPasswordText+"\n")

	cfg := mustParse(t, fakeEnv{envMTXUser: "svc", envMTXPassFile: passPath})

	if cfg.mtxCreds.Pass != testPasswordText {
		t.Fatalf("Pass = %q, want %q", cfg.mtxCreds.Pass, testPasswordText)
	}
}

func TestParseSettingsKeepsSecondTrailingNewlineFromPasswordFile(t *testing.T) {
	passPath := writeTestFile(t, "pass", testPasswordText+"\n\n")

	cfg := mustParse(t, fakeEnv{envMTXPassFile: passPath})

	if cfg.mtxCreds.Pass != testPasswordText+"\n" {
		t.Fatalf("Pass = %q, want only one newline removed", cfg.mtxCreds.Pass)
	}
}

func TestParseSettingsRejectsPasswordAndPasswordFileTogether(t *testing.T) {
	passPath := writeTestFile(t, "pass", testPasswordText)

	_, _, err := parseSettings(nil, fakeEnv{envMTXPass: "x", envMTXPassFile: passPath}.lookup, &discardWriter{})

	if err == nil {
		t.Fatal("parseSettings accepted MTXUI_MTX_PASS and MTXUI_MTX_PASS_FILE together")
	}
}

func TestParseSettingsRejectsMissingPasswordFile(t *testing.T) {
	_, _, err := parseSettings(nil, fakeEnv{envMTXPassFile: "/nonexistent/pass"}.lookup, &discardWriter{})

	if err == nil {
		t.Fatal("parseSettings accepted a password file that does not exist")
	}
}

func TestParseSettingsReadsCallbackListenFromFlagAndEnvironment(t *testing.T) {
	fromEnv := mustParse(t, fakeEnv{envCallbackListen: ":9000"})
	fromFlag := mustParse(t, fakeEnv{envCallbackListen: ":9000"}, "--callback-listen", ":9100")

	if fromEnv.callbackListen != ":9000" || fromFlag.callbackListen != ":9100" {
		t.Fatalf("callbackListen = %q / %q, want :9000 from env and :9100 from flag",
			fromEnv.callbackListen, fromFlag.callbackListen)
	}
}
