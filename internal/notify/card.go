// Package notify sends monitoring events to email, Telegram and Discord. HandleMonitorEvent only queues a
// message; a worker goroutine sends it, debounced, from a bounded queue, with retries.
package notify

import (
	"slices"
	"strings"
	"unicode"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// Card names one notification channel. Its string form is the API path segment.
type Card string

// The three notification channels.
const (
	CardEmail    Card = "email"
	CardTelegram Card = "telegram"
	CardDiscord  Card = "discord"
)

// settingKeyPrefix starts the key under which each card's settings are sealed in the store.
const settingKeyPrefix = "notify."

// maxPathLength bounds one channel path in a filter.
const maxPathLength = 128

// Cards returns the three cards in display order.
func Cards() []Card {
	return []Card{CardEmail, CardTelegram, CardDiscord}
}

// ParseCard returns the card called name and whether it exists.
func ParseCard(name string) (Card, bool) {
	card := Card(name)
	return card, slices.Contains(Cards(), card)
}

// settingKey returns the store key of a card's settings.
func settingKey(card Card) string {
	return settingKeyPrefix + string(card)
}

// sendableKinds are the monitoring events a card may send. Their names are the monitor kinds.
var sendableKinds = []monitor.Kind{
	monitor.KindOnline, monitor.KindOffline, monitor.KindRead, monitor.KindUnread,
	monitor.KindSegmentComplete, monitor.KindConnect, monitor.KindDisconnect,
}

// defaultEvents are the events a new card sends: a source connecting and disconnecting.
var defaultEvents = []string{string(monitor.KindOnline), string(monitor.KindOffline)}

// SendableEvents returns the names of the events a card can send, in display order.
func SendableEvents() []string {
	names := make([]string, 0, len(sendableKinds))
	for _, kind := range sendableKinds {
		names = append(names, string(kind))
	}
	return names
}

// isSendable reports whether name is an event a card can send.
func isSendable(name string) bool {
	return slices.Contains(SendableEvents(), name)
}

// Filter is the part of every card's settings that picks the events and channels it sends.
type Filter struct {
	Enabled bool     `json:"enabled"`
	Events  []string `json:"events"`
	Paths   []string `json:"paths"`
}

// defaultFilter is a card that is off and sends the default events on every channel.
func defaultFilter() Filter {
	return Filter{Events: slices.Clone(defaultEvents)}
}

// Wants reports whether the card sends ev. Paths empty means every monitored channel. A connection event has
// no path, so it is sent only when no channel list is set.
func (f Filter) Wants(ev monitor.Event) bool {
	if !f.Enabled || !slices.Contains(f.Events, string(ev.Kind)) {
		return false
	}
	if len(f.Paths) == 0 {
		return true
	}
	return ev.Path != "" && slices.Contains(f.Paths, ev.Path)
}

// validate refuses a filter with no event, an event that cannot be sent, or a channel path that is not a path.
func (f Filter) validate() error {
	if len(f.Events) == 0 {
		return invalid("choose at least one event")
	}
	for _, name := range f.Events {
		if !isSendable(name) {
			return invalid("%q is not an event that notifications can send", name)
		}
	}
	for _, path := range f.Paths {
		if err := checkPath(path); err != nil {
			return err
		}
	}
	return nil
}

// checkPath refuses an empty channel path, a long one, or one with control characters.
func checkPath(path string) error {
	if path == "" || len(path) > maxPathLength || hasControl(path) {
		return invalid("channel path %q is not valid", clean(path))
	}
	return nil
}

// hasControl reports whether s holds a control character, a line break among them.
func hasControl(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}

// clean removes control characters so that text from outside can be shown in a message.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
