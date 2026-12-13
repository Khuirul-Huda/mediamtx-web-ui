package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Environment variables for secrets. The _FILE variants read the value from a file, which suits Docker secrets.
const (
	envSecretKeyFile = "MTXUI_SECRET_KEY_FILE"
	envSecretKey     = "MTXUI_SECRET_KEY"
	envMTXPassFile   = "MTXUI_MTX_PASS_FILE"
)

// bindSecretFlags registers the secret-key file flag. The inline key is read only from the environment.
func bindSecretFlags(fs *flag.FlagSet, env envLookup, raw *rawSettings) {
	fs.StringVar(&raw.secretKeyFile, "secret-key-file", envString(env, envSecretKeyFile, ""),
		"file holding the base64 key that seals secrets in the database")
	raw.secretKeyInline = envString(env, envSecretKey, "")
}

// envSecret returns the secret from valueVar, or from the file named by fileVar with one trailing
// newline removed. Setting both variables is an error, because the operator must pick one source.
func envSecret(env envLookup, valueVar, fileVar string) (string, error) {
	value := envString(env, valueVar, "")
	path := envString(env, fileVar, "")
	if value != "" && path != "" {
		return "", fmt.Errorf("%s and %s cannot both be set", valueVar, fileVar)
	}
	if path == "" {
		return value, nil
	}
	return readSecretFile(path)
}

// readSecretFile returns the file's contents without one trailing newline.
func readSecretFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading secret file: %w", err)
	}
	return trimOneNewline(string(data)), nil
}

// trimOneNewline removes a single trailing "\n" or "\r\n", and nothing more.
func trimOneNewline(text string) string {
	if trimmed, ok := strings.CutSuffix(text, "\r\n"); ok {
		return trimmed
	}
	return strings.TrimSuffix(text, "\n")
}
