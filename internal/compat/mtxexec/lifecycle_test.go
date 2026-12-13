package mtxexec

import (
	"context"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
)

// TestRunOnInitReceivesInterruptWhenServerStops proves that a long-running hook is sent an
// interrupt when its path ends, and that MediaMTX waits for it before exiting.
func TestRunOnInitReceivesInterruptWhenServerStops(t *testing.T) {
	fx := newFixture(t)
	srv := startServer(t, "paths:\n  cam/wait:\n    runOnInit: '"+fx.hook("wait")+"'\n")
	client := clientFor(srv)
	waitFor(t, hookWait, func() bool { _, err := client.Path(context.Background(), "cam/wait"); return err == nil },
		"path cam/wait was not created")

	srv.stop(t)

	// The hook logs its own start ("wait") and then, when it receives the signal, logs the signal.
	records := fx.records(t)
	want := []string{"signalled", "interrupt"}
	if len(records) != 2 || !equalWords(records[1].Argv, want) {
		t.Fatalf("records = %q, want a start followed by %q", argvs(records), want)
	}
}

// TestFailingRunOnInitDoesNotStopThePathFromBeingPublished proves that a hook that exits with
// an error is logged but leaves the path usable.
func TestFailingRunOnInitDoesNotStopThePathFromBeingPublished(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/fail"
	srv := startServer(t, "paths:\n  "+path+":\n    runOnInit: '"+fx.hook("fail")+"'\n")
	client := clientFor(srv)

	stop := publisher(t, "rtsp://"+srv.rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	stop()

	if got := countEvent(fx.records(t), "fail"); got != 1 {
		t.Fatalf("failing hook ran %d times, want 1 (no restart configured)", got)
	}
}

// TestRunOnInitRestartFlagControlsRerunAfterExit proves that a hook which exits at once runs
// once without runOnInitRestart and again, after a pause, with it.
func TestRunOnInitRestartFlagControlsRerunAfterExit(t *testing.T) {
	fx := newFixture(t)
	startServer(t, "paths:\n  cam/once:\n    runOnInit: '"+fx.hook("once")+"'\n"+
		"  cam/again:\n    runOnInit: '"+fx.hook("again")+"'\n    runOnInitRestart: yes\n")

	waitFor(t, hookWait, func() bool { return countEvent(fx.records(t), "again") >= 2 },
		"restarting hook did not run twice")
	if got := countEvent(fx.records(t), "once"); got != 1 {
		t.Fatalf("hook without restart ran %d times, want 1", got)
	}
}

// TestRunOnInitFFmpegPublisherMakesThePathReady proves that a runOnInit publisher which streams
// to its own path makes that path online, and that a reader can open it.
func TestRunOnInitFFmpegPublisherMakesThePathReady(t *testing.T) {
	requireFFmpeg(t)
	const path = "cam/self"
	rtsp := mtxtest.FreeTCPAddr(t)
	publish := "ffmpeg -hide_banner -loglevel error -re -f lavfi -i testsrc=size=160x120:rate=25" +
		" -c:v libx264 -preset ultrafast -pix_fmt yuv420p -f rtsp -rtsp_transport tcp rtsp://" + rtsp + "/$MTX_PATH"
	srv := startServerOn(t, rtsp, "paths:\n  "+path+":\n    runOnInit: '"+publish+"'\n")
	client := clientFor(srv)

	waitOnline(t, client, path, longWait)
	if !readFor(t, "rtsp://"+rtsp+"/"+path, time.Second) {
		t.Fatal("reader could not open the stream published by runOnInit")
	}
}
