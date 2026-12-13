package monitor

import (
	"context"
	"time"
)

// Event is one monitored occurrence. Path is empty for the server-wide connection events.
// Details holds the MediaMTX variables of the event, as text, and never a secret.
type Event struct {
	Path    string
	Kind    Kind
	At      time.Time
	Details map[string]string
}

// EventSink receives every stored event. HandleMonitorEvent must not block.
type EventSink interface {
	HandleMonitorEvent(ctx context.Context, e Event)
}
