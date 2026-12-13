package mtxexec

import (
	"testing"
	"time"
)

// eventConfig gives one path every reader, publisher and connection hook, each recording its
// event name. The global connect hooks fire for publishers and readers alike.
func eventConfig(fx *fixture, path string) string {
	return `runOnConnect: '` + fx.hook("connect") + `'
runOnDisconnect: '` + fx.hook("disconnect") + `'
paths:
  ` + path + `:
    runOnAvailable: '` + fx.hook("available", "$MTX_PATH", "$MTX_SOURCE_TYPE") + `'
    runOnUnavailable: '` + fx.hook("unavailable", "$MTX_PATH") + `'
    runOnOnline: '` + fx.hook("online", "$MTX_PATH") + `'
    runOnOffline: '` + fx.hook("offline", "$MTX_PATH") + `'
    runOnRead: '` + fx.hook("read", "$MTX_PATH", "$MTX_READER_TYPE") + `'
    runOnUnread: '` + fx.hook("unread", "$MTX_PATH") + `'
`
}

// TestPublisherAndReaderHooksFireInLifecycleOrder proves which hooks fire for a publisher and a
// reader, and the causal order between them: a reader starts only after the stream is available
// and online, and its unread hook follows its read hook. Hooks run as concurrent processes, so
// events that are not causally ordered (for example online and available) may be logged in
// either order.
func TestPublisherAndReaderHooksFireInLifecycleOrder(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/events"
	srv := startServer(t, eventConfig(fx, path))
	client := clientFor(srv)

	stopPublisher := publisher(t, "rtsp://"+srv.rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	if !readFor(t, "rtsp://"+srv.rtsp+"/"+path, time.Second) {
		t.Fatal("reader could not open the published stream")
	}
	stopPublisher()
	waitFor(t, mediaWait, func() bool { return countEvent(fx.records(t), "unavailable") == 1 },
		"unavailable hook did not fire")

	records := fx.records(t)
	if !eventsInOrder(records, "available", "read") || !eventsInOrder(records, "online", "read") {
		t.Fatalf("read did not follow available and online: %q", argvs(records))
	}
	if !eventsInOrder(records, "read", "unread") {
		t.Fatalf("unread did not follow read: %q", argvs(records))
	}
	if countEvent(records, "offline") != 1 || countEvent(records, "unavailable") != 1 {
		t.Fatalf("offline/unavailable not fired once each: %q", argvs(records))
	}
}

// TestHookEnvironmentDescribesThePublisherAndReader proves the MTX_ variables a publisher and a
// reader hook receive: the path, the source type and the reader type.
func TestHookEnvironmentDescribesThePublisherAndReader(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/env"
	srv := startServer(t, eventConfig(fx, path))
	client := clientFor(srv)

	stopPublisher := publisher(t, "rtsp://"+srv.rtsp+"/"+path)
	waitOnline(t, client, path, mediaWait)
	readFor(t, "rtsp://"+srv.rtsp+"/"+path, time.Second)
	stopPublisher()
	waitFor(t, mediaWait, func() bool { return countEvent(fx.records(t), "unavailable") == 1 },
		"unavailable hook did not fire")

	records := fx.records(t)
	assertEnv(t, firstWithEvent(t, records, "available"), "MTX_SOURCE_TYPE", "rtspSession")
	assertEnv(t, firstWithEvent(t, records, "read"), "MTX_READER_TYPE", "rtspSession")
	assertEnv(t, firstWithEvent(t, records, "read"), "MTX_PATH", path)
	if countEvent(records, "connect") < 2 || countEvent(records, "disconnect") < 2 {
		t.Fatalf("connect/disconnect hooks: got %q, want one per connection", argvs(records))
	}
}

// assertEnv checks that the hook record carries key=want in its environment.
func assertEnv(t *testing.T, rec record, key, want string) {
	t.Helper()
	if got := rec.Env[key]; got != want {
		t.Fatalf("%s = %q, want %q (argv %q)", key, got, want, rec.Argv)
	}
}
