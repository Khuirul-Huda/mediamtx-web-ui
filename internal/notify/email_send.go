package notify

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"
)

// SMTP timeouts and the name this client gives itself.
const (
	smtpDialTimeout    = 10 * time.Second
	smtpSessionTimeout = 30 * time.Second
	smtpHelloName      = "mtx-ui"
)

// errNoSTARTTLS refuses a server that does not offer STARTTLS when STARTTLS is required.
var errNoSTARTTLS = errors.New("the server does not offer STARTTLS, which is required")

// errLoginWithoutTLS refuses a login over a session that is not encrypted.
var errLoginWithoutTLS = errors.New("a login is never sent over a session without TLS")

// SMTPSender sends one message through an SMTP server. Its TLS settings must verify the server certificate.
type SMTPSender struct {
	Host     string
	Port     int
	Security string
	Username string
	Password string
	From     string
	To       []string
	TLS      *tls.Config
}

// Send delivers msg. Errors never contain the password, and a rejected temporary reply or a network error is
// marked retryable.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	payload, err := s.message(msg)
	if err != nil {
		return &SendError{Text: err.Error()}
	}
	if err := s.transmit(ctx, payload); err != nil {
		return &SendError{Text: redactText(err.Error(), s.Password), Retryable: isTransient(err)}
	}
	return nil
}

// message builds the RFC 5322 text of msg, sent now.
func (s *SMTPSender) message(msg Message) ([]byte, error) {
	return buildMessage(mailParts{From: s.From, To: s.To, Subject: msg.Subject, Body: msg.Body, SentAt: time.Now()})
}

// transmit runs one SMTP session that delivers payload. ctx ends the session early.
func (s *SMTPSender) transmit(ctx context.Context, payload []byte) error {
	conn, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := conn.SetDeadline(time.Now().Add(smtpSessionTimeout)); err != nil {
		return fmt.Errorf("setting the session deadline: %w", err)
	}
	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return fmt.Errorf("reading the SMTP greeting: %w", err)
	}
	defer func() { _ = client.Close() }()
	return s.converse(client, payload)
}

// connect dials the server, and starts TLS at once for implicit TLS.
func (s *SMTPSender) connect(ctx context.Context) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: smtpDialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)))
	if err != nil {
		return nil, fmt.Errorf("connecting to the SMTP server: %w", err)
	}
	if s.Security != SecurityTLS {
		return conn, nil
	}
	tlsConn := tls.Client(conn, s.tlsConfig())
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("TLS handshake: %w", err)
	}
	return tlsConn, nil
}

// tlsConfig returns the TLS settings of the session. A sender without settings verifies the host with the system roots.
func (s *SMTPSender) tlsConfig() *tls.Config {
	if s.TLS != nil {
		return s.TLS
	}
	return productionTLS(s.Host)
}

// converse runs the SMTP dialogue: greeting, STARTTLS, login, then the message.
func (s *SMTPSender) converse(c *smtp.Client, payload []byte) error {
	if err := c.Hello(smtpHelloName); err != nil {
		return fmt.Errorf("EHLO: %w", err)
	}
	if s.Security == SecurityStartTLS {
		if err := s.startTLS(c); err != nil {
			return err
		}
	}
	if err := s.authenticate(c); err != nil {
		return err
	}
	return s.deliver(c, payload)
}

// startTLS upgrades the session. It fails when the server does not offer STARTTLS.
func (s *SMTPSender) startTLS(c *smtp.Client) error {
	if offered, _ := c.Extension("STARTTLS"); !offered {
		return errNoSTARTTLS
	}
	if err := c.StartTLS(s.tlsConfig()); err != nil {
		return fmt.Errorf("STARTTLS: %w", err)
	}
	return nil
}

// authenticate logs in with AUTH PLAIN. It runs only over an encrypted session.
func (s *SMTPSender) authenticate(c *smtp.Client) error {
	if s.Username == "" {
		return nil
	}
	if s.Security == SecurityNone {
		return errLoginWithoutTLS
	}
	if err := c.Auth(plainAuth{username: s.Username, password: s.Password}); err != nil {
		return fmt.Errorf("AUTH PLAIN: %w", err)
	}
	return nil
}

// deliver sends the envelope and the message. The message is accepted once DATA completes, so a failed QUIT
// does not change the outcome.
func (s *SMTPSender) deliver(c *smtp.Client, payload []byte) error {
	from, err := parseAddress(s.From)
	if err != nil {
		return fmt.Errorf("from address: %w", err)
	}
	if err := c.Mail(from.Address); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}
	for _, to := range s.To {
		recipient, err := parseAddress(to)
		if err != nil {
			return fmt.Errorf("recipient: %w", err)
		}
		if err := c.Rcpt(recipient.Address); err != nil {
			return fmt.Errorf("RCPT TO: %w", err)
		}
	}
	return writeData(c, payload)
}

// writeData sends DATA and the message text, dot-stuffed by the client.
func writeData(c *smtp.Client, payload []byte) error {
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}
	if _, err := w.Write(payload); err != nil {
		_ = w.Close()
		return fmt.Errorf("writing the message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("ending the message: %w", err)
	}
	_ = c.Quit()
	return nil
}

// isTransient reports whether a failed session may succeed on another try: a 4xx reply or a network failure.
func isTransient(err error) bool {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		return reply.Code >= 400 && reply.Code < 500
	}
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

// plainAuth is the AUTH PLAIN exchange. SMTPSender uses it only over an encrypted session.
type plainAuth struct {
	username string
	password string
}

// Start returns the single PLAIN response: an empty authorisation identity, the user and the password.
func (a plainAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.username + "\x00" + a.password), nil
}

// Next ends the exchange after the server's final answer. PLAIN has no challenge, so any challenge is refused.
func (a plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, errors.New("unexpected AUTH PLAIN challenge")
	}
	return nil, nil
}
