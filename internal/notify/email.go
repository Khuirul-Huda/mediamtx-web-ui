package notify

import (
	"crypto/tls"
	"errors"
	"net"
	"net/mail"
	"slices"
	"strings"
)

// The security modes of the SMTP server. none is plain SMTP, allowed only to the loopback address.
const (
	SecurityStartTLS = "starttls"
	SecurityTLS      = "tls"
	SecurityNone     = "none"
)

// Limits of the email card.
const (
	maxRecipients = 10
	maxPort       = 65535
	maxHostLength = 253
)

// errLineBreak refuses an address or header text that holds a line break, which would let it add headers.
var errLineBreak = errors.New("a line break is not allowed in an address or header")

// EmailDocument is the settings of the email card.
type EmailDocument struct {
	Filter
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Security string   `json:"security"`
	Username string   `json:"username"`
	Password string   `json:"password"`
	From     string   `json:"from"`
	To       []string `json:"to"`
}

// Validate checks the server, the login and the addresses.
func (d *EmailDocument) Validate() error {
	if err := d.Filter.validate(); err != nil {
		return err
	}
	if err := d.validateServer(); err != nil {
		return err
	}
	return d.validateAddresses()
}

// validateServer checks the host, the port and the security mode.
func (d *EmailDocument) validateServer() error {
	if !validHost(d.Host) {
		return invalid("email: the SMTP host is required and must be a host name or an IP address")
	}
	if d.Port < 1 || d.Port > maxPort {
		return invalid("email: the port must be between 1 and 65535")
	}
	switch d.Security {
	case SecurityStartTLS, SecurityTLS:
	case SecurityNone:
		if !isLoopbackHost(d.Host) {
			return invalid("email: plain SMTP is allowed only to the loopback address; choose STARTTLS or implicit TLS")
		}
	default:
		return invalid("email: the security must be starttls, tls or none")
	}
	return d.validateLogin()
}

// validateLogin checks the login. A login is sent only over an encrypted session.
func (d *EmailDocument) validateLogin() error {
	if hasControl(d.Username) || hasControl(d.Password) {
		return invalid("email: the login must not contain line breaks")
	}
	if d.Password != "" && d.Username == "" {
		return invalid("email: a username is needed when a password is set")
	}
	if d.Username != "" && d.Security == SecurityNone {
		return invalid("email: a login needs STARTTLS or implicit TLS")
	}
	return nil
}

// validateAddresses checks the sender and the recipients.
func (d *EmailDocument) validateAddresses() error {
	if _, err := parseAddress(d.From); err != nil {
		return invalid("email: the from address is not a valid email address")
	}
	if len(d.To) == 0 || len(d.To) > maxRecipients {
		return invalid("email: give between 1 and %d recipient addresses", maxRecipients)
	}
	for _, to := range d.To {
		if _, err := parseAddress(to); err != nil {
			return invalid("email: recipient %q is not a valid email address", clean(to))
		}
	}
	return nil
}

// Secrets returns the SMTP password.
func (d *EmailDocument) Secrets() []*string {
	return []*string{&d.Password}
}

// Sender returns the SMTP sender for these settings, which verifies the server certificate.
func (d *EmailDocument) Sender() Sender {
	return &SMTPSender{
		Host: d.Host, Port: d.Port, Security: d.Security, Username: d.Username, Password: d.Password,
		From: d.From, To: slices.Clone(d.To), TLS: productionTLS(d.Host),
	}
}

// productionTLS returns the TLS settings for host: system roots, the host name checked, TLS 1.2 at least.
func productionTLS(host string) *tls.Config {
	return &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
}

// parseAddress parses one email address and refuses line breaks.
func parseAddress(raw string) (*mail.Address, error) {
	if hasControl(raw) {
		return nil, errLineBreak
	}
	return mail.ParseAddress(raw)
}

// validHost accepts a host name or an IP address, without spaces, paths, ports or user information.
func validHost(host string) bool {
	if host == "" || len(host) > maxHostLength || hasControl(host) {
		return false
	}
	if net.ParseIP(host) != nil {
		return true
	}
	return !strings.ContainsAny(host, " \t/\\@:[]?#")
}

// isLoopbackHost reports whether host is the loopback address or localhost.
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
