package notify

import (
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// debounceWindow is how long a repeat of the same card, channel and event is held back.
const debounceWindow = 60 * time.Second

// debounceKey identifies the repeats that one window holds back.
type debounceKey struct {
	card Card
	path string
	kind monitor.Kind
}

// window is the start of one debounce window and how many repeats it has held back.
type window struct {
	start      time.Time
	suppressed int
}

// debouncer sends the first event of each key and holds back the repeats that follow inside the window.
type debouncer struct {
	windows map[debounceKey]window
}

// newDebouncer returns a debouncer with no windows open.
func newDebouncer() *debouncer {
	return &debouncer{windows: make(map[debounceKey]window)}
}

// admit reports whether an event for key at time at is sent now. When it is, suppressed is the number of
// repeats the previous window held back, so the message can say how many it stands for.
func (d *debouncer) admit(key debounceKey, at time.Time) (suppressed int, send bool) {
	d.forget(at)
	current, open := d.windows[key]
	if open && at.Sub(current.start) < debounceWindow {
		current.suppressed++
		d.windows[key] = current
		return 0, false
	}
	if open {
		suppressed = current.suppressed
	}
	d.windows[key] = window{start: at}
	return suppressed, true
}

// forget drops the windows that have ended and held back nothing, so the map does not grow without bound.
func (d *debouncer) forget(now time.Time) {
	for key, w := range d.windows {
		if w.suppressed == 0 && now.Sub(w.start) >= debounceWindow {
			delete(d.windows, key)
		}
	}
}
