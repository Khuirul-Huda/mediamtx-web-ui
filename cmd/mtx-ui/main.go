// Command mtx-ui serves the mtx-ui web UI and JSON API in front of a MediaMTX server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// version is the release version; the build sets it with -ldflags "-X main.version=...".
var version = "dev"

// Exit codes: success, a runtime failure, and a usage or configuration error.
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

// Subcommand names. Arguments that start with a flag mean serve.
const (
	cmdServe       = "serve"
	cmdVersion     = "version"
	cmdUsers       = "users"
	cmdSecrets     = "secrets"
	cmdHealthcheck = "healthcheck"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run executes one mtx-ui command and returns its exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	command, rest := splitCommand(args)
	switch command {
	case cmdServe:
		return runServe(ctx, rest, stderr)
	case cmdVersion:
		fmt.Fprintln(stdout, version)
		return exitOK
	case cmdUsers:
		return runUsers(ctx, rest, stdout, stderr)
	case cmdSecrets:
		return runSecrets(ctx, rest, stdout, stderr)
	case cmdHealthcheck:
		return runHealthcheck(ctx, rest, stderr)
	default:
		fmt.Fprintf(stderr, "mtx-ui: unknown command %q (use serve, users, secrets, healthcheck or version)\n", command)
		return exitUsage
	}
}

// splitCommand separates the subcommand from its arguments. With no subcommand it is serve.
func splitCommand(args []string) (string, []string) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return cmdServe, args
	}
	return args[0], args[1:]
}

// runServe parses the serve flags, validates them and runs the server until ctx ends.
func runServe(ctx context.Context, args []string, stderr io.Writer) int {
	cfg, positional, err := parseSettings(args, os.LookupEnv, stderr)
	if err != nil {
		return reportUsage(stderr, err)
	}
	if len(positional) > 0 {
		fmt.Fprintf(stderr, "mtx-ui: unexpected argument %q\n", positional[0])
		return exitUsage
	}
	if err := cfg.validate(); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitUsage
	}
	box, err := openSecretBox(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitUsage
	}
	if err := serve(ctx, cfg, box, stderr); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// reportUsage prints a flag or configuration error on one line. Help is not an error.
func reportUsage(stderr io.Writer, err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
	return exitUsage
}
