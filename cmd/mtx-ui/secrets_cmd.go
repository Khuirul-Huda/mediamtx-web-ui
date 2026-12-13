package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// secretsUsage is shown when the secrets subcommand is malformed.
const secretsUsage = "usage: mtx-ui secrets rotate [--data DIR] [--secret-key-file FILE] --new-key-file FILE"

// rotateCommand is the secrets subcommand that moves every sealed value to a new key.
const rotateCommand = "rotate"

// rotateOptions are the inputs of secrets rotate: where the current key and database are, and the new key file.
type rotateOptions struct {
	current    settings
	newKeyFile string
}

// runSecrets handles the secrets subcommand. Only "rotate" exists.
func runSecrets(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != rotateCommand {
		fmt.Fprintf(stderr, "mtx-ui: %s\n", secretsUsage)
		return exitUsage
	}
	return runRotate(ctx, args[1:], stdout, stderr)
}

// runRotate re-seals the database under the new key file and prints what to change next.
func runRotate(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts, err := parseRotateOptions(args, os.LookupEnv, stderr)
	if err != nil {
		return reportUsage(stderr, err)
	}
	newBox, err := readKeyFileBox(opts.newKeyFile)
	if err != nil {
		fmt.Fprintf(stderr, "mtx-ui: new key: %v\n", err)
		return exitUsage
	}
	if err := requireDatabase(opts.current.dataDir); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitFailure
	}
	oldBox, err := loadSecretBox(opts.current)
	if err != nil {
		fmt.Fprintf(stderr, "mtx-ui: current key: %v\n", err)
		return exitUsage
	}
	if err := rekeyDatabase(ctx, opts.current.dataDir, oldBox, newBox); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitFailure
	}
	printRotated(stdout, opts.newKeyFile)
	return exitOK
}

// parseRotateOptions reads the rotate flags. The current key comes from the same sources as serve.
func parseRotateOptions(args []string, env envLookup, stderr io.Writer) (rotateOptions, error) {
	fs := flag.NewFlagSet("mtx-ui secrets rotate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raw := &rawSettings{}
	fs.StringVar(&raw.dataDir, "data", envString(env, envDataDir, defaultDataDir), "data directory")
	bindSecretFlags(fs, env, raw)
	newKey := fs.String("new-key-file", "", "file holding the new base64 key (required)")
	if err := fs.Parse(args); err != nil {
		return rotateOptions{}, err
	}
	if fs.NArg() > 0 {
		return rotateOptions{}, fmt.Errorf("unexpected argument %q; %s", fs.Arg(0), secretsUsage)
	}
	if *newKey == "" {
		return rotateOptions{}, fmt.Errorf("--new-key-file is required; %s", secretsUsage)
	}
	current := settings{dataDir: raw.dataDir, secretKeyFile: raw.secretKeyFile, secretKeyInline: raw.secretKeyInline}
	return rotateOptions{current: current, newKeyFile: *newKey}, nil
}

// requireDatabase fails when the database is missing, so rotate never creates an empty one.
func requireDatabase(dataDir string) error {
	path := filepath.Join(dataDir, dbFileName)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("no database at %s", path)
	}
	return nil
}

// rekeyDatabase opens the database with oldBox and re-seals it with newBox in one transaction.
// It holds the data directory lock, so it refuses while mtx-ui is serving from dataDir.
func rekeyDatabase(ctx context.Context, dataDir string, oldBox, newBox *secretbox.Box) error {
	lock, err := lockDataDir(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.release() }()
	st, err := store.Open(ctx, filepath.Join(dataDir, dbFileName), oldBox)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer func() { _ = st.Close() }()
	if err := st.Rekey(ctx, newBox); err != nil {
		return fmt.Errorf("re-sealing secrets: %w", err)
	}
	return nil
}

// printRotated tells the operator how to make the new key the one mtx-ui uses.
func printRotated(stdout io.Writer, newKeyFile string) {
	fmt.Fprintln(stdout, "Secrets re-sealed with the new key.")
	fmt.Fprintf(stdout, "Point --secret-key-file (or MTXUI_SECRET_KEY_FILE) at %s,\n", newKeyFile)
	fmt.Fprintln(stdout, "or replace <data>/secret.key with that file, then restart mtx-ui.")
}
