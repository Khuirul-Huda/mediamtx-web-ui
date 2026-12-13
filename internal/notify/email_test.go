package notify

import (
	"strings"
	"testing"
)

// validEmail returns settings that pass validation, for a test to change one field at a time.
func validEmail() *EmailDocument {
	return &EmailDocument{
		Filter:   enabledFilter(),
		Host:     "smtp.example.com",
		Port:     587,
		Security: SecurityStartTLS,
		Username: "mtx",
		Password: "pw",
		From:     "mtx-ui <alerts@example.com>",
		To:       []string{"ops@example.com"},
	}
}

func TestEmailValidateAcceptsCompleteSettings(t *testing.T) {
	if err := validEmail().Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestEmailValidateRefusesBadSettings(t *testing.T) {
	cases := []struct {
		name   string
		change func(*EmailDocument)
	}{
		{"host missing", func(d *EmailDocument) { d.Host = "" }},
		{"host with a slash", func(d *EmailDocument) { d.Host = "smtp.example.com/x" }},
		{"host with a space", func(d *EmailDocument) { d.Host = "smtp example.com" }},
		{"port zero", func(d *EmailDocument) { d.Port = 0 }},
		{"port above 65535", func(d *EmailDocument) { d.Port = 65536 }},
		{"unknown security", func(d *EmailDocument) { d.Security = "plain" }},
		{"plain SMTP to a public host", func(d *EmailDocument) { d.Security = SecurityNone; d.Username = "" }},
		{"plain SMTP with a login", func(d *EmailDocument) { d.Security = SecurityNone; d.Host = "127.0.0.1" }},
		{"password without a username", func(d *EmailDocument) { d.Username = "" }},
		{"username with a line break", func(d *EmailDocument) { d.Username = "mtx\r\nRCPT TO:<x@y>" }},
		{"from is not an address", func(d *EmailDocument) { d.From = "nobody" }},
		{"from with a line break", func(d *EmailDocument) { d.From = "a@example.com\r\nBcc: x@example.com" }},
		{"no recipients", func(d *EmailDocument) { d.To = nil }},
		{"more than ten recipients", func(d *EmailDocument) { d.To = manyAddresses(11) }},
		{"recipient with a line break", func(d *EmailDocument) { d.To = []string{"a@example.com\r\nBcc: b@example.com"} }},
		{"recipient is not an address", func(d *EmailDocument) { d.To = []string{"ops at example"} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := validEmail()
			tc.change(doc)

			if err := doc.Validate(); err == nil {
				t.Fatal("Validate accepted the settings")
			}
		})
	}
}

func TestEmailAcceptsPlainSMTPOnlyToTheLoopback(t *testing.T) {
	doc := validEmail()
	doc.Host = "localhost"
	doc.Security = SecurityNone
	doc.Username = ""
	doc.Password = ""

	if err := doc.Validate(); err != nil {
		t.Fatalf("Validate on loopback: %v", err)
	}
}

func TestEmailSenderUsesTheConfiguredServer(t *testing.T) {
	doc := validEmail()

	sender, ok := doc.Sender().(*SMTPSender)

	if !ok {
		t.Fatalf("Sender is %T", doc.Sender())
	}
	if sender.Host != "smtp.example.com" || sender.Port != 587 || sender.Security != SecurityStartTLS {
		t.Fatalf("sender = %+v", sender)
	}
	if sender.TLS == nil || sender.TLS.ServerName != "smtp.example.com" {
		t.Fatal("the sender does not verify the certificate for the host")
	}
}

func manyAddresses(n int) []string {
	out := make([]string, 0, n)
	for i := range n {
		out = append(out, "user"+strings.Repeat("x", i%3)+"@example.com")
	}
	return out
}
