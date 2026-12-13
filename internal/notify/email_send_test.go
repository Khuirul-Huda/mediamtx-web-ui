package notify

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"slices"
	"strings"
	"testing"
)

// trustingTLS returns client settings that trust the fake server's certificate for 127.0.0.1.
func trustingTLS(pool *x509.CertPool) *tls.Config {
	return &tls.Config{RootCAs: pool, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12}
}

// smtpSenderTo returns a sender for the fake server on port with the given security.
func smtpSenderTo(port int, security string, pool *x509.CertPool) *SMTPSender {
	return &SMTPSender{
		Host: "127.0.0.1", Port: port, Security: security, Username: "mtx", Password: "pw",
		From: "alerts@example.com", To: []string{"ops@example.com"}, TLS: trustingTLS(pool),
	}
}

func hasCommand(log []string, prefix string) bool {
	return slices.ContainsFunc(log, func(c string) bool { return strings.HasPrefix(c, prefix) })
}

func TestSMTPSendUpgradesWithSTARTTLSThenAuthenticatesAndDelivers(t *testing.T) {
	cert, pool := testCertificate(t)
	fake := &fakeSMTP{offerStartTLS: true, user: "mtx", pass: "pw", tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	port := fake.start(t)
	sender := smtpSenderTo(port, SecurityStartTLS, pool)

	err := sender.Send(context.Background(), Message{Subject: "[mtx-ui] café: source connected", Body: "12:00"})

	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	log := fake.commandLog()
	if !hasCommand(log, "plain STARTTLS") || !hasCommand(log, "tls AUTH PLAIN") || !hasCommand(log, "tls DATA") {
		t.Fatalf("command log = %v", log)
	}
	if hasCommand(log, "plain AUTH") || hasCommand(log, "plain MAIL") {
		t.Fatalf("credentials or mail went out before encryption: %v", log)
	}
	if data := fake.dataSent(); !strings.Contains(data, "From: alerts@example.com") || !strings.Contains(data, "Subject: =?utf-8?") {
		t.Fatalf("delivered data = %q", data)
	}
}

func TestSMTPSendRefusesToSendWhenSTARTTLSIsNotOffered(t *testing.T) {
	cert, pool := testCertificate(t)
	fake := &fakeSMTP{offerStartTLS: false, user: "mtx", pass: "pw", tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	port := fake.start(t)
	sender := smtpSenderTo(port, SecurityStartTLS, pool)

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err == nil {
		t.Fatal("Send succeeded without STARTTLS")
	}
	if log := fake.commandLog(); hasCommand(log, "plain AUTH") || hasCommand(log, "plain MAIL") || hasCommand(log, "tls MAIL") {
		t.Fatalf("mail or credentials were sent without TLS: %v", log)
	}
}

func TestSMTPSendRefusesACertificateTheSystemDoesNotTrust(t *testing.T) {
	cert, _ := testCertificate(t)
	fake := &fakeSMTP{offerStartTLS: true, user: "mtx", pass: "pw", tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	port := fake.start(t)
	sender := smtpSenderTo(port, SecurityStartTLS, nil)

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err == nil {
		t.Fatal("Send trusted a self-signed certificate")
	}
	if hasCommand(fake.commandLog(), "tls AUTH") {
		t.Fatal("credentials were sent over an unverified connection")
	}
}

func TestSMTPSendWithImplicitTLSDelivers(t *testing.T) {
	cert, pool := testCertificate(t)
	fake := &fakeSMTP{implicitTLS: true, user: "mtx", pass: "pw", tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	port := fake.start(t)
	sender := smtpSenderTo(port, SecurityTLS, pool)

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err != nil {
		t.Fatalf("Send over implicit TLS: %v", err)
	}
	if !hasCommand(fake.commandLog(), "tls DATA") {
		t.Fatalf("command log = %v", fake.commandLog())
	}
}

func TestSMTPSendToLoopbackWithoutSecuritySendsWithoutLogin(t *testing.T) {
	fake := &fakeSMTP{}
	port := fake.start(t)
	sender := &SMTPSender{Host: "127.0.0.1", Port: port, Security: SecurityNone, From: "alerts@example.com", To: []string{"ops@example.com"}}

	err := sender.Send(context.Background(), Message{Subject: "s"})

	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if hasCommand(fake.commandLog(), "plain AUTH") {
		t.Fatal("a login was attempted without TLS")
	}
}

func TestSMTPSendNeverPutsThePasswordInAnError(t *testing.T) {
	cert, pool := testCertificate(t)
	fake := &fakeSMTP{offerStartTLS: true, user: "mtx", pass: "right", tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	port := fake.start(t)
	sender := smtpSenderTo(port, SecurityStartTLS, pool)
	sender.Password = "wrong-pw-xyz"

	err := sender.Send(context.Background(), Message{Subject: "s"})

	var sendErr *SendError
	if !errors.As(err, &sendErr) {
		t.Fatalf("err = %v, want a SendError", err)
	}
	if strings.Contains(err.Error(), "wrong-pw-xyz") {
		t.Fatalf("error contains the password: %v", err)
	}
	if sendErr.Retryable {
		t.Fatal("a rejected login was marked retryable")
	}
}

func TestSMTPTemporaryRejectionIsRetryableAndPermanentIsNot(t *testing.T) {
	cases := []struct {
		name      string
		reply     string
		retryable bool
	}{
		{"451 is retried", "451 try again later", true},
		{"550 is not retried", "550 no such mailbox", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cert, pool := testCertificate(t)
			fake := &fakeSMTP{offerStartTLS: true, user: "mtx", pass: "pw", mailReply: tc.reply, tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
			port := fake.start(t)

			err := smtpSenderTo(port, SecurityStartTLS, pool).Send(context.Background(), Message{Subject: "s"})

			var sendErr *SendError
			if !errors.As(err, &sendErr) || sendErr.Retryable != tc.retryable {
				t.Fatalf("err = %v, want retryable=%v", err, tc.retryable)
			}
		})
	}
}

func TestProductionTLSRequiresTLS12AndVerifiesTheCertificate(t *testing.T) {
	cfg := productionTLS("mail.example.com")

	if cfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("MinVersion = %x, want TLS 1.2", cfg.MinVersion)
	}
	if cfg.InsecureSkipVerify || cfg.ServerName != "mail.example.com" {
		t.Fatalf("config = %+v", cfg)
	}
}
