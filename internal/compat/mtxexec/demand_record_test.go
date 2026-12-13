package mtxexec

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtxtest"
)

// TestRunOnDemandStartsThePublisherAndRunOnUnDemandFiresAfterTheReaderLeaves proves that a reader
// starts the runOnDemand source, and that runOnUnDemand fires and the source goes offline once the
// reader has gone and runOnDemandCloseAfter has passed.
func TestRunOnDemandStartsThePublisherAndRunOnUnDemandFiresAfterTheReaderLeaves(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/demand"
	rtsp := mtxtest.FreeTCPAddr(t)
	source := "ffmpeg -hide_banner -loglevel error -re -f lavfi -i testsrc=size=160x120:rate=25" +
		" -c:v libx264 -preset ultrafast -pix_fmt yuv420p -f rtsp -rtsp_transport tcp rtsp://" + rtsp + "/$MTX_PATH"
	srv := startServerOn(t, rtsp, "paths:\n  "+path+`:
    runOnDemand: '`+source+`'
    runOnDemandCloseAfter: 3s
    runOnUnDemand: '`+fx.hook("undem", "$MTX_PATH")+`'
`)
	client := clientFor(srv)
	if pathOnline(t, client, path) {
		t.Fatal("path is online before any reader asked for it")
	}

	if !readFor(t, "rtsp://"+rtsp+"/"+path, 2*time.Second) {
		t.Fatal("reader could not open the on-demand stream")
	}

	waitFor(t, longWait, func() bool { return countEvent(fx.records(t), "undem") == 1 },
		"runOnUnDemand did not fire after the reader left")
	waitFor(t, hookWait, func() bool { return !pathOnline(t, client, path) },
		"on-demand source was still online after runOnUnDemand")
}

// TestRecordSegmentHooksFireWithTheSegmentPath proves that runOnRecordSegmentCreate receives the
// path of a new segment, and that runOnRecordSegmentComplete receives the same path, with the
// segment's duration, once the segment is finished and written.
func TestRecordSegmentHooksFireWithTheSegmentPath(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/rec"
	recordDir := filepath.Join(fx.dir, "rec")
	srv := startServer(t, "paths:\n  "+path+`:
    record: yes
    recordPath: '`+recordDir+`/%path/%Y-%m-%d_%H-%M-%S-%f'
    recordSegmentDuration: 2s
    runOnRecordSegmentCreate: '`+fx.hook("segc", "$MTX_PATH", "$MTX_SEGMENT_PATH")+`'
    runOnRecordSegmentComplete: '`+fx.hook("segd", "$MTX_PATH", "$MTX_SEGMENT_PATH", "$MTX_SEGMENT_DURATION")+`'
`)
	client := clientFor(srv)

	stop := publisher(t, "rtsp://"+srv.rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	time.Sleep(3 * time.Second)
	stop()
	waitFor(t, mediaWait, func() bool { return countEvent(fx.records(t), "segd") >= 1 },
		"runOnRecordSegmentComplete did not fire")

	records := fx.records(t)
	created := firstWithEvent(t, records, "segc")
	completed := firstWithEvent(t, records, "segd")
	if created.Argv[1] != path || completed.Argv[1] != path {
		t.Fatalf("segment hooks name path %q and %q, want %q", created.Argv[1], completed.Argv[1], path)
	}
	if created.Argv[2] != completed.Argv[2] {
		t.Fatalf("segment path changed between create and complete: %q then %q", created.Argv[2], completed.Argv[2])
	}
	if filepath.Dir(created.Argv[2]) != filepath.Join(recordDir, path) {
		t.Fatalf("segment %q is not under %q", created.Argv[2], filepath.Join(recordDir, path))
	}
	requireDuration(t, completed.Argv[3])
	if _, err := os.Stat(completed.Argv[2]); err != nil {
		t.Fatalf("segment file missing when complete fired: %v", err)
	}
}

// firstWithEvent returns the first record whose event word is event, failing the test if none is.
func firstWithEvent(t *testing.T, records []record, event string) record {
	t.Helper()
	for _, rec := range records {
		if len(rec.Argv) > 0 && rec.Argv[0] == event {
			return rec
		}
	}
	t.Fatalf("no %s record in %q", event, argvs(records))
	return record{}
}

// requireDuration fails the test unless value is a positive number of seconds.
func requireDuration(t *testing.T, value string) {
	t.Helper()
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || seconds <= 0 {
		t.Fatalf("segment duration %q is not a positive number of seconds", value)
	}
}
