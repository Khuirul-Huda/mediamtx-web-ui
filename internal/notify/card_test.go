package notify

import (
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

func TestWantsSendsOnlyChosenEventsOnChosenChannels(t *testing.T) {
	online := monitor.Event{Path: "cam/front", Kind: monitor.KindOnline}
	connect := monitor.Event{Kind: monitor.KindConnect}
	cases := []struct {
		name   string
		filter Filter
		ev     monitor.Event
		want   bool
	}{
		{"enabled card and chosen event", Filter{Enabled: true, Events: []string{"online"}}, online, true},
		{"disabled card sends nothing", Filter{Events: []string{"online"}}, online, false},
		{"event not chosen", Filter{Enabled: true, Events: []string{"offline"}}, online, false},
		{"channel not in the list", Filter{Enabled: true, Events: []string{"online"}, Paths: []string{"other"}}, online, false},
		{"channel in the list", Filter{Enabled: true, Events: []string{"online"}, Paths: []string{"cam/front"}}, online, true},
		{"connection event with a channel list is not sent", Filter{Enabled: true, Events: []string{"connect"}, Paths: []string{"cam/front"}}, connect, false},
		{"connection event with no channel list is sent", Filter{Enabled: true, Events: []string{"connect"}}, connect, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.filter.Wants(tc.ev)

			if got != tc.want {
				t.Fatalf("Wants = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidateFilterRefusesBadEventsAndPaths(t *testing.T) {
	cases := []struct {
		name   string
		filter Filter
	}{
		{"no events chosen", Filter{}},
		{"event that cannot be sent", Filter{Events: []string{"available"}}},
		{"unknown event name", Filter{Events: []string{"explode"}}},
		{"empty channel path", Filter{Events: []string{"online"}, Paths: []string{""}}},
		{"channel path with a line break", Filter{Events: []string{"online"}, Paths: []string{"cam\r\nBcc: x"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.filter.validate()

			if err == nil {
				t.Fatal("validate accepted the filter")
			}
		})
	}
}

func TestCardsAreEmailTelegramDiscordInOrder(t *testing.T) {
	got := Cards()

	want := []Card{CardEmail, CardTelegram, CardDiscord}
	if len(got) != len(want) {
		t.Fatalf("Cards = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Cards[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseCardRejectsUnknownNames(t *testing.T) {
	_, ok := ParseCard("sms")

	if ok {
		t.Fatal("ParseCard accepted an unknown card")
	}
}
