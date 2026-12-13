package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeTelegram answers sendMessage calls and records the last request it saw.
type fakeTelegram struct {
	mu     sync.Mutex
	path   string
	body   map[string]any
	server *httptest.Server
}

// newFakeTelegram answers every call with status and reply. "{path}" in reply becomes the request path.
func newFakeTelegram(t *testing.T, status int, reply string) *fakeTelegram {
	t.Helper()
	f := &fakeTelegram{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.path = r.URL.Path
		_ = json.Unmarshal(raw, &f.body)
		f.mu.Unlock()
		w.WriteHeader(status)
		_, _ = io.WriteString(w, strings.ReplaceAll(reply, "{path}", r.URL.Path))
	}))
	t.Cleanup(f.server.Close)
	return f
}

func TestTelegramSendPostsTheTextToTheBotEndpoint(t *testing.T) {
	fake := newFakeTelegram(t, http.StatusOK, "{}")
	sender := &TelegramSender{BaseURL: fake.server.URL, Token: "123:ABC", ChatID: "-10042", Client: newHTTPClient()}

	err := sender.Send(context.Background(), Message{Subject: "[mtx-ui] cam: source connected", Body: "2026-06-01 12:00:00 UTC"})

	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if fake.path != "/bot123:ABC/sendMessage" {
		t.Fatalf("path = %q", fake.path)
	}
	if fake.body["chat_id"] != "-10042" {
		t.Fatalf("chat_id = %v", fake.body["chat_id"])
	}
	if _, hasMode := fake.body["parse_mode"]; hasMode {
		t.Fatal("a parse_mode was sent")
	}
	text, _ := fake.body["text"].(string)
	if !strings.HasPrefix(text, "[mtx-ui] cam: source connected\n") {
		t.Fatalf("text = %q", text)
	}
}

func TestTelegramErrorsNeverContainTheToken(t *testing.T) {
	const token = "999:TOPSECRET"
	fake := newFakeTelegram(t, http.StatusUnauthorized, `{"description":"bad request for {path}"}`)
	sender := &TelegramSender{BaseURL: fake.server.URL, Token: token, ChatID: "1", Client: newHTTPClient()}

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err == nil {
		t.Fatal("Send succeeded on HTTP 401")
	}
	if strings.Contains(err.Error(), token) {
		t.Fatalf("error leaks the token: %v", err)
	}
}

func TestTelegramNetworkErrorsNeverContainTheToken(t *testing.T) {
	const token = "777:NETSECRET"
	sender := &TelegramSender{BaseURL: "http://127.0.0.1:1", Token: token, ChatID: "1", Client: newHTTPClient()}

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("err = %v, want an error without the token", err)
	}
}

func TestTelegramDocumentRefusesMalformedTokenAndChat(t *testing.T) {
	cases := []struct {
		name  string
		token string
		chat  string
	}{
		{"token without colon", "ABC", "1"},
		{"chat id with letters", "1:ABC", "chat-one"},
		{"empty chat id", "1:ABC", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := &TelegramDocument{Filter: enabledFilter(), Token: tc.token, ChatID: tc.chat}

			if err := doc.Validate(); err == nil {
				t.Fatal("Validate accepted the settings")
			}
		})
	}
}
