package mtxexec

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// TestQueryStringReachesHooksPercentEncodedAndNeverAsShellSyntax publishes with a query string
// that tries to inject a command. MediaMTX passes MTX_QUERY percent-encoded, and the hook never
// runs the injected command.
func TestQueryStringReachesHooksPercentEncodedAndNeverAsShellSyntax(t *testing.T) {
	fx := newFixture(t)
	const path = "cam/query"
	const rawQuery = "x=a;touch%20" // what the publisher sends after "?"
	injected := filepath.Join(fx.dir, "pwned")
	srv := startServer(t, `paths:
  `+path+`:
    runOnAvailable: '`+fx.hook("avail", "$MTX_QUERY")+`'
`)
	client := clientFor(srv)

	stop := publisher(t, "rtsp://"+srv.rtsp+"/"+path+"?"+rawQuery+injected)
	waitOnline(t, client, path, mediaWait)
	stop()

	records := fx.records(t)
	if len(records) == 0 {
		t.Fatal("runOnAvailable did not run")
	}
	want := []string{"avail", url.QueryEscape(rawQuery + injected)}
	if got := records[0].Argv; !equalWords(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	if _, err := os.Stat(injected); err == nil {
		t.Fatal("the injected command ran: a file was created")
	}
}

// equalWords reports whether two argv slices hold the same words in the same order.
func equalWords(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
