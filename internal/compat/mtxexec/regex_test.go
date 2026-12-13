package mtxexec

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
)

// startupTimeout bounds how long a MediaMTX that should refuse its config may take to exit.
const startupTimeout = 15 * time.Second

// TestRunOnInitIsRefusedForRegexAndAllOthersPaths proves that runOnInit is refused, with a
// startup error, on a regular expression path and on all_others.
func TestRunOnInitIsRefusedForRegexAndAllOthersPaths(t *testing.T) {
	fx := newFixture(t)
	cases := map[string]string{
		"regex path": "paths:\n  \"~^cam(\\\\d+)$\":\n    runOnInit: '" + fx.hook("init") + "'\n",
		"all_others": "paths:\n  all_others:\n    runOnInit: '" + fx.hook("init") + "'\n",
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			out := runExpectingRefusal(t, extra)
			if !strings.Contains(out, "does not support option 'runOnInit'") {
				t.Fatalf("MediaMTX output does not name the refused option:\n%s", out)
			}
		})
	}
}

// runExpectingRefusal starts MediaMTX with baseConfig+extra and returns its output once it exits
// with an error. It fails the test if MediaMTX keeps running.
func runExpectingRefusal(t *testing.T, extra string) string {
	t.Helper()
	binary := requireBinary(t)
	dir := t.TempDir()
	cfg := filepath.Join(dir, "mediamtx.yml")
	writeFile(t, cfg, baseConfig(mtxtest.FreeTCPAddr(t), mtxtest.FreeTCPAddr(t))+extra)
	ctx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, cfg).CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("MediaMTX kept running with a refused runOnInit")
	}
	if err == nil {
		t.Fatalf("MediaMTX exited without error:\n%s", out)
	}
	return string(out)
}

// TestRegexPathCapturesReachHooksAndOtherHooksAreAllowed proves that $G1 holds the first capture
// group of a regular expression path, and that runOnAvailable is accepted on that path.
func TestRegexPathCapturesReachHooksAndOtherHooksAreAllowed(t *testing.T) {
	fx := newFixture(t)
	const path = "cam7"
	srv := startServer(t, "paths:\n  \"~^cam(\\\\d+)$\":\n    runOnAvailable: '"+
		fx.hook("rx", "$G1", "$MTX_PATH")+"'\n")
	client := clientFor(srv)

	stop := publisher(t, "rtsp://"+srv.rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	stop()

	waitFor(t, hookWait, func() bool { return len(fx.records(t)) > 0 }, "runOnAvailable did not run")
	want := []string{"rx", "7", path}
	if got := fx.records(t)[0].Argv; !equalWords(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}
