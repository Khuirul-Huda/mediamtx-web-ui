package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// usersUsage is shown when the users subcommand is malformed.
const usersUsage = "usage: mtx-ui users reset [--data DIR] <name>"

// runUsers handles the users subcommand. Only "reset" exists.
func runUsers(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "reset" {
		fmt.Fprintf(stderr, "mtx-ui: %s\n", usersUsage)
		return exitUsage
	}
	cfg, positional, err := parseSettings(args[1:], os.LookupEnv, stderr)
	if err != nil {
		return reportUsage(stderr, err)
	}
	if len(positional) != 1 {
		fmt.Fprintf(stderr, "mtx-ui: %s\n", usersUsage)
		return exitUsage
	}
	box, err := openSecretBox(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitUsage
	}
	if err := resetUser(ctx, dataAccess{dir: cfg.dataDir, box: box}, positional[0], stdout); err != nil {
		fmt.Fprintf(stderr, "mtx-ui: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// resetUser clears a user's credential and prints a one-time enrollment link.
func resetUser(ctx context.Context, access dataAccess, name string, stdout io.Writer) error {
	st, authSvc, err := openAuth(ctx, access)
	if err != nil {
		return err
	}
	defer st.Close()
	user, err := st.UserByName(ctx, strings.ToLower(name))
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no user named %q", name)
	}
	if err != nil {
		return fmt.Errorf("looking up user: %w", err)
	}
	token, err := authSvc.ResetUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("resetting user: %w", err)
	}
	fmt.Fprintf(stdout, "Enrollment link (valid 24 h): /#/enroll?token=%s\n", token)
	fmt.Fprintln(stdout, "Prefix it with this server's address, e.g. https://host:port")
	return nil
}
