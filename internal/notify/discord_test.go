package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiscordSendPostsContentWithoutMentions(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	sender := &DiscordSender{Endpoint: server.URL, Client: newHTTPClient()}

	err := sender.Send(context.Background(), Message{Subject: "[mtx-ui] cam: source connected", Body: "time"})

	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	mentions, _ := got["allowed_mentions"].(map[string]any)
	parse, isList := mentions["parse"].([]any)
	if !isList || len(parse) != 0 {
		t.Fatalf("allowed_mentions = %v, want parse []", got["allowed_mentions"])
	}
	if content, _ := got["content"].(string); !strings.HasPrefix(content, "[mtx-ui] cam: source connected") {
		t.Fatalf("content = %q", content)
	}
}

func TestDiscordContentIsTruncatedTo2000Characters(t *testing.T) {
	long := strings.Repeat("é", 2500)

	got := truncateRunes(long, discordContentLimit)

	if n := len([]rune(got)); n != discordContentLimit {
		t.Fatalf("length = %d runes, want %d", n, discordContentLimit)
	}
}

func TestWebhookURLAllowList(t *testing.T) {
	cases := []struct {
		name string
		url  string
		ok   bool
	}{
		{"discord.com webhook", "https://discord.com/api/webhooks/1234/token-abc", true},
		{"discordapp.com webhook", "https://discordapp.com/api/webhooks/1234/token-abc", true},
		{"plain http refused", "http://discord.com/api/webhooks/1234/token", false},
		{"other host refused", "https://example.com/api/webhooks/1234/token", false},
		{"lookalike host refused", "https://discord.com.example.com/api/webhooks/1/t", false},
		{"other path refused", "https://discord.com/api/channels/1/messages", false},
		{"bare webhook path refused", "https://discord.com/api/webhooks/", false},
		{"user info refused", "https://user:pw@discord.com/api/webhooks/1/t", false},
		{"explicit port refused", "https://discord.com:8443/api/webhooks/1/t", false},
		{"line break refused", "https://discord.com/api/webhooks/1/t\r\nHost: x", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkWebhookURL(tc.url)

			if (err == nil) != tc.ok {
				t.Fatalf("checkWebhookURL(%q) = %v, want ok=%v", tc.url, err, tc.ok)
			}
		})
	}
}
