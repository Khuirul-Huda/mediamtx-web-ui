package notify

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var mailSentAt = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func TestBuildMessageWritesPlainUTF8HeadersWithCRLF(t *testing.T) {
	raw, err := buildMessage(mailParts{
		From: "alerts@example.com", To: []string{"ops@example.com"},
		Subject: "[mtx-ui] café: source connected", Body: "line one\nline two", SentAt: mailSentAt,
	})

	if err != nil {
		t.Fatalf("buildMessage: %v", err)
	}
	text := string(raw)
	for _, header := range []string{"From: alerts@example.com\r\n", "To: ops@example.com\r\n", "MIME-Version: 1.0\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n", "Date: Mon, 01 Jun 2026 12:00:00 +0000\r\n"} {
		if !strings.Contains(text, header) {
			t.Fatalf("missing header %q in:\n%s", header, text)
		}
	}
	if strings.Contains(text, "café") {
		t.Fatal("the subject was sent as raw UTF-8 instead of an encoded word")
	}
	if bare := bytes.Count(raw, []byte("\n")) - bytes.Count(raw, []byte("\r\n")); bare != 0 {
		t.Fatalf("%d bare LF line endings", bare)
	}
}

func TestBuildMessageRefusesLineBreaksInAnyHeaderField(t *testing.T) {
	cases := []struct {
		name  string
		parts mailParts
	}{
		{"from", mailParts{From: "a@example.com\r\nBcc: x@example.com", To: []string{"b@example.com"}}},
		{"to", mailParts{From: "a@example.com", To: []string{"b@example.com\nBcc: x@example.com"}}},
		{"subject", mailParts{From: "a@example.com", To: []string{"b@example.com"}, Subject: "hi\r\nBcc: x"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := buildMessage(tc.parts); err == nil {
				t.Fatal("buildMessage accepted a line break")
			}
		})
	}
}

func TestBuildMessageMessageIDUsesTheSenderDomain(t *testing.T) {
	raw, err := buildMessage(mailParts{From: "alerts@mail.example.org", To: []string{"ops@example.com"}, SentAt: mailSentAt})

	if err != nil {
		t.Fatalf("buildMessage: %v", err)
	}
	if !strings.Contains(string(raw), "Message-ID: <") || !strings.Contains(string(raw), "@mail.example.org>\r\n") {
		t.Fatalf("Message-ID does not use the sender domain:\n%s", raw)
	}
}
