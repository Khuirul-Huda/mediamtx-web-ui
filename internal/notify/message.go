package notify

import (
	"fmt"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// messagePrefix starts every notification subject.
const messagePrefix = "[mtx-ui]"

// timeLayout formats the time line of a message, in local time.
const timeLayout = "2006-01-02 15:04:05 MST"

// Message is one notification: a subject line and the details below it.
type Message struct {
	Subject string
	Body    string
}

// eventLabels says each sendable event in words.
var eventLabels = map[monitor.Kind]string{
	monitor.KindOnline:          "source connected",
	monitor.KindOffline:         "source disconnected",
	monitor.KindRead:            "viewer started",
	monitor.KindUnread:          "viewer stopped",
	monitor.KindSegmentComplete: "recording segment complete",
	monitor.KindConnect:         "server connection opened",
	monitor.KindDisconnect:      "server connection closed",
}

// detailKeyOf names the one MediaMTX detail a message may show for each event. Every other detail, such as a
// query string, a segment path or a command, is left out of messages.
var detailKeyOf = map[monitor.Kind]string{
	monitor.KindOnline:          "sourceType",
	monitor.KindOffline:         "sourceType",
	monitor.KindRead:            "readerType",
	monitor.KindUnread:          "readerType",
	monitor.KindSegmentComplete: "segmentDuration",
	monitor.KindConnect:         "connType",
	monitor.KindDisconnect:      "connType",
}

// describe builds the message for ev. suppressed counts the repeats that the debounce held back before it.
func describe(ev monitor.Event, suppressed int) Message {
	head := eventLabels[ev.Kind]
	if path := clean(ev.Path); path != "" {
		head = path + ": " + head
	}
	if detail := detailOf(ev); detail != "" {
		head += " (" + detail + ")"
	}
	if suppressed > 0 {
		head += fmt.Sprintf(" (and %d more)", suppressed)
	}
	return Message{
		Subject: messagePrefix + " " + head,
		Body:    ev.At.Local().Format(timeLayout),
	}
}

// detailOf returns the allowed detail of ev, cleaned of control characters, or "".
func detailOf(ev monitor.Event) string {
	key, ok := detailKeyOf[ev.Kind]
	if !ok {
		return ""
	}
	return clean(ev.Details[key])
}

// testMessage is the message the Send test button sends at now.
func testMessage(now time.Time) Message {
	return Message{
		Subject: messagePrefix + " test message",
		Body:    "This message was sent by the Send test button. " + now.Local().Format(timeLayout),
	}
}

// plainText is the whole message as one text, for chat services that take one text field.
func plainText(msg Message) string {
	return msg.Subject + "\n" + msg.Body
}

// truncateRunes returns at most limit characters of s, so that a provider's length limit is not exceeded.
func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit])
}
