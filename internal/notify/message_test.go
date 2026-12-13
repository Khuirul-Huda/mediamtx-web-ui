package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

var messageAt = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func TestDescribeFormatsPathLabelAndTheAllowedDetail(t *testing.T) {
	ev := monitor.Event{Path: "cam/front", Kind: monitor.KindOnline, At: messageAt,
		Details: map[string]string{"sourceType": "rtspSession"}}

	msg := describe(ev, 0)

	if want := "[mtx-ui] cam/front: source connected (rtspSession)"; msg.Subject != want {
		t.Fatalf("subject = %q, want %q", msg.Subject, want)
	}
	if want := messageAt.Local().Format(timeLayout); msg.Body != want {
		t.Fatalf("body = %q, want %q", msg.Body, want)
	}
}

func TestDescribeNeverSendsDetailsOutsideTheAllowList(t *testing.T) {
	ev := monitor.Event{Path: "cam", Kind: monitor.KindSegmentComplete, At: messageAt, Details: map[string]string{
		"segmentPath":     "/recordings/cam/secret.mp4",
		"segmentDuration": "10.0",
		"password":        "hunter2",
	}}

	msg := describe(ev, 0)

	text := msg.Subject + msg.Body
	for _, leaked := range []string{"/recordings", "hunter2", "secret.mp4"} {
		if strings.Contains(text, leaked) {
			t.Fatalf("message leaks %q: %q", leaked, text)
		}
	}
	if !strings.Contains(msg.Subject, "(10.0)") {
		t.Fatalf("segment duration missing from %q", msg.Subject)
	}
}

func TestDescribeNamesConnectionEventsWithoutAPath(t *testing.T) {
	ev := monitor.Event{Kind: monitor.KindConnect, At: messageAt, Details: map[string]string{"connType": "rtsp"}}

	msg := describe(ev, 0)

	if want := "[mtx-ui] server connection opened (rtsp)"; msg.Subject != want {
		t.Fatalf("subject = %q, want %q", msg.Subject, want)
	}
}

func TestDescribeSaysHowManyEventsWereSuppressed(t *testing.T) {
	ev := monitor.Event{Path: "cam", Kind: monitor.KindOffline, At: messageAt}

	msg := describe(ev, 3)

	if !strings.HasSuffix(msg.Subject, "(and 3 more)") {
		t.Fatalf("subject = %q, want the suppressed count", msg.Subject)
	}
}

func TestDescribeRemovesLineBreaksFromThePath(t *testing.T) {
	ev := monitor.Event{Path: "cam\r\nBcc: someone@example.com", Kind: monitor.KindOnline, At: messageAt}

	msg := describe(ev, 0)

	if strings.ContainsAny(msg.Subject, "\r\n") {
		t.Fatalf("subject has a line break: %q", msg.Subject)
	}
}

func TestTestMessageSaysItIsATest(t *testing.T) {
	msg := testMessage(messageAt)

	if msg.Subject != "[mtx-ui] test message" {
		t.Fatalf("subject = %q", msg.Subject)
	}
	if !strings.Contains(msg.Body, "Send test") {
		t.Fatalf("body = %q", msg.Body)
	}
}
