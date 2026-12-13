package notify

import (
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

func TestAdmitSuppressesRepeatsInsideTheWindowAndReportsThemAfterwards(t *testing.T) {
	d := newDebouncer()
	key := debounceKey{card: CardEmail, path: "cam", kind: monitor.KindOnline}

	suppressed, sent := d.admit(key, testEpoch)
	if !sent || suppressed != 0 {
		t.Fatalf("first event: sent=%v suppressed=%d", sent, suppressed)
	}
	for _, offset := range []time.Duration{time.Second, 2 * time.Second} {
		if _, sent := d.admit(key, testEpoch.Add(offset)); sent {
			t.Fatalf("event at %v inside the window was sent", offset)
		}
	}

	suppressed, sent = d.admit(key, testEpoch.Add(debounceWindow+time.Second))

	if !sent || suppressed != 2 {
		t.Fatalf("after the window: sent=%v suppressed=%d, want true and 2", sent, suppressed)
	}
}

func TestAdmitKeepsSeparateWindowsForEachPathKindAndCard(t *testing.T) {
	d := newDebouncer()
	base := debounceKey{card: CardEmail, path: "cam", kind: monitor.KindOnline}
	other := []debounceKey{
		{card: CardEmail, path: "garage", kind: monitor.KindOnline},
		{card: CardEmail, path: "cam", kind: monitor.KindOffline},
		{card: CardDiscord, path: "cam", kind: monitor.KindOnline},
	}
	d.admit(base, testEpoch)

	for _, key := range other {
		if _, sent := d.admit(key, testEpoch); !sent {
			t.Fatalf("key %+v was debounced by another window", key)
		}
	}
}
