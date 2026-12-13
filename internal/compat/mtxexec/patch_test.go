package mtxexec

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
)

// patchPath is the path the PATCH tests create through the mtx client.
const patchPath = "cam/patch"

// newPatchServer starts MediaMTX with no paths of its own and creates patchPath through the
// client. The returned fixture records every hook run.
func newPatchServer(t *testing.T) (*fixture, *server, context.Context) {
	t.Helper()
	fx := newFixture(t)
	srv := startServer(t, "")
	ctx := context.Background()
	mustNoError(t, clientFor(srv).AddPathConfig(ctx, patchPath, json.RawMessage(`{"source":"publisher"}`)))
	return fx, srv, ctx
}

// TestRunOnInitSetByPatchRunsAtOnceWithoutRestartingServer proves that a runOnInit set with PATCH
// on an existing path runs straight away, while MediaMTX keeps running.
func TestRunOnInitSetByPatchRunsAtOnceWithoutRestartingServer(t *testing.T) {
	fx, srv, ctx := newPatchServer(t)
	pid := srv.cmd.Process.Pid

	mustNoError(t, clientFor(srv).PatchPathConfig(ctx, patchPath,
		json.RawMessage(`{"runOnInit":"`+fx.hook("wait")+`"}`)))

	waitFor(t, 5*time.Second, func() bool { return countEvent(fx.records(t), "wait") == 1 },
		"runOnInit set by PATCH did not run")
	if srv.cmd.Process.Pid != pid {
		t.Fatal("MediaMTX process changed")
	}
}

// TestChangingAnotherFieldRestartsRunOnInitButKeepsTheHook proves that a PATCH that changes
// another field of the path restarts the path's running runOnInit (it receives an interrupt and
// is started again), and that the hook and the changed field are both kept.
func TestChangingAnotherFieldRestartsRunOnInitButKeepsTheHook(t *testing.T) {
	fx, srv, ctx := newPatchServer(t)
	client := clientFor(srv)
	mustNoError(t, client.PatchPathConfig(ctx, patchPath, json.RawMessage(`{"runOnInit":"`+fx.hook("wait")+`"}`)))
	waitFor(t, 5*time.Second, func() bool { return countEvent(fx.records(t), "wait") == 1 }, "hook did not start")

	mustNoError(t, client.PatchPathConfig(ctx, patchPath, json.RawMessage(`{"maxReaders":3}`)))

	waitFor(t, hookWait, func() bool { return countEvent(fx.records(t), "wait") == 2 },
		"runOnInit was not started again after the change")
	if !eventsInOrder(fx.records(t), "wait", "signalled", "wait") {
		t.Fatalf("hook was not interrupted and restarted: %q", argvs(fx.records(t)))
	}
	conf, err := client.PathConfig(ctx, patchPath)
	mustNoError(t, err)
	assertField(t, conf, "runOnInit", fx.hook("wait"))
	assertField(t, conf, "maxReaders", "3")
}

// TestPatchWithTheSameValueDoesNotRestartRunOnInit proves that a PATCH that sets a field to the
// value it already has does not interrupt or restart a running runOnInit.
func TestPatchWithTheSameValueDoesNotRestartRunOnInit(t *testing.T) {
	fx, srv, ctx := newPatchServer(t)
	client := clientFor(srv)
	mustNoError(t, client.PatchPathConfig(ctx, patchPath, json.RawMessage(`{"runOnInit":"`+fx.hook("wait")+`"}`)))
	waitFor(t, hookWait, func() bool { return countEvent(fx.records(t), "wait") == 1 }, "hook did not start")
	mustNoError(t, client.PatchPathConfig(ctx, patchPath, json.RawMessage(`{"maxReaders":3}`)))
	waitFor(t, hookWait, func() bool { return countEvent(fx.records(t), "wait") == 2 }, "hook was not restarted")

	mustNoError(t, client.PatchPathConfig(ctx, patchPath, json.RawMessage(`{"maxReaders":3}`)))
	time.Sleep(settleWait)
	if got := countEvent(fx.records(t), "wait"); got != 2 {
		t.Fatalf("runOnInit started %d times, want 2 (an unchanged PATCH must not restart it)", got)
	}
}

// TestRunOnReadSetByPatchFiresForTheNextReader proves that a runOnRead set with PATCH applies to
// the next reader without a restart.
func TestRunOnReadSetByPatchFiresForTheNextReader(t *testing.T) {
	fx := newFixture(t)
	rtsp := mtxtest.FreeTCPAddr(t)
	srv := startServerOn(t, rtsp, "")
	client := clientFor(srv)
	ctx := context.Background()
	const path = "cam/readpatch"
	mustNoError(t, client.AddPathConfig(ctx, path, json.RawMessage(`{"source":"publisher"}`)))
	mustNoError(t, client.PatchPathConfig(ctx, path, json.RawMessage(`{"runOnRead":"`+fx.hook("read", "$MTX_PATH")+`"}`)))

	stop := publisher(t, "rtsp://"+rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	readFor(t, "rtsp://"+rtsp+"/"+path, time.Second)
	stop()

	waitFor(t, mediaWait, func() bool { return countEvent(fx.records(t), "read") == 1 },
		"runOnRead set by PATCH did not fire")
}

// mustNoError stops the test when err is not nil.
func mustNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// assertField checks that a raw JSON path config holds key with the given text form.
func assertField(t *testing.T, conf json.RawMessage, key, want string) {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(conf, &fields); err != nil {
		t.Fatalf("decoding path config: %v", err)
	}
	if got := fieldText(fields[key]); got != want {
		t.Fatalf("%s = %q, want %q", key, got, want)
	}
}

// fieldText renders a decoded JSON value as text: strings as they are, numbers as JSON.
func fieldText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}
