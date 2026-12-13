package notify

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSMTP is a small SMTP server for tests. It speaks just enough ESMTP for one message: EHLO, STARTTLS,
// AUTH PLAIN, MAIL, RCPT, DATA and QUIT. It records each command with whether the session was encrypted.
type fakeSMTP struct {
	implicitTLS   bool
	offerStartTLS bool
	mailReply     string // when set, MAIL FROM answers this line instead of 250
	user, pass    string
	tlsConfig     *tls.Config

	mu        sync.Mutex
	commands  []string
	delivered string
}

// commandLog returns the recorded commands, each prefixed "tls " or "plain ".
func (f *fakeSMTP) commandLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.commands...)
}

// dataSent returns the message body the server accepted.
func (f *fakeSMTP) dataSent() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.delivered
}

// start listens on the loopback address and returns its port. The server stops with the test.
func (f *fakeSMTP) start(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if f.implicitTLS {
		ln = tls.NewListener(ln, f.tlsConfig)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go f.accept(ln)
	return ln.Addr().(*net.TCPAddr).Port
}

func (f *fakeSMTP) accept(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go f.serve(conn)
	}
}

// smtpSession is one client connection being served.
type smtpSession struct {
	fake *fakeSMTP
	conn net.Conn
	in   *bufio.Reader
	tls  bool
}

func (f *fakeSMTP) serve(conn net.Conn) {
	defer conn.Close()
	s := &smtpSession{fake: f, conn: conn, in: bufio.NewReader(conn), tls: f.implicitTLS}
	s.reply("220 fake.test ESMTP ready")
	for s.step() {
	}
}

// step reads and answers one command. It returns false when the session is over.
func (s *smtpSession) step() bool {
	line, err := s.in.ReadString('\n')
	if err != nil {
		return false
	}
	cmd := strings.TrimRight(line, "\r\n")
	s.fake.record(s.tls, cmd)
	upper := strings.ToUpper(cmd)
	switch {
	case strings.HasPrefix(upper, "EHLO"):
		s.ehlo()
	case upper == "STARTTLS":
		return s.startTLS()
	case strings.HasPrefix(upper, "AUTH PLAIN "):
		s.authPlain(strings.TrimSpace(cmd[len("AUTH PLAIN "):]))
	case strings.HasPrefix(upper, "MAIL FROM:"):
		s.mail()
	case strings.HasPrefix(upper, "RCPT TO:"):
		s.reply("250 ok")
	case upper == "DATA":
		s.data()
	case upper == "QUIT":
		s.reply("221 bye")
		return false
	default:
		s.reply("500 unknown command")
	}
	return true
}

func (f *fakeSMTP) record(encrypted bool, cmd string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	prefix := "plain "
	if encrypted {
		prefix = "tls "
	}
	f.commands = append(f.commands, prefix+cmd)
}

func (s *smtpSession) reply(line string) {
	_, _ = fmt.Fprintf(s.conn, "%s\r\n", line)
}

func (s *smtpSession) ehlo() {
	_, _ = fmt.Fprintf(s.conn, "250-fake.test\r\n")
	if s.fake.offerStartTLS && !s.tls {
		_, _ = fmt.Fprintf(s.conn, "250-STARTTLS\r\n")
	}
	if s.tls {
		_, _ = fmt.Fprintf(s.conn, "250-AUTH PLAIN\r\n")
	}
	s.reply("250 8BITMIME")
}

func (s *smtpSession) startTLS() bool {
	if !s.fake.offerStartTLS || s.tls {
		s.reply("502 STARTTLS not offered")
		return true
	}
	s.reply("220 go ahead")
	upgraded := tls.Server(s.conn, s.fake.tlsConfig)
	if err := upgraded.Handshake(); err != nil {
		return false
	}
	s.conn = upgraded
	s.in = bufio.NewReader(upgraded)
	s.tls = true
	return true
}

func (s *smtpSession) authPlain(encoded string) {
	if !s.tls {
		s.reply("530 must issue STARTTLS first")
		return
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		s.reply("501 bad base64")
		return
	}
	parts := strings.Split(string(raw), "\x00")
	if len(parts) == 3 && parts[1] == s.fake.user && parts[2] == s.fake.pass {
		s.reply("235 authenticated")
		return
	}
	s.reply("535 authentication failed")
}

func (s *smtpSession) mail() {
	if s.fake.mailReply != "" {
		s.reply(s.fake.mailReply)
		return
	}
	s.reply("250 sender ok")
}

func (s *smtpSession) data() {
	s.reply("354 end with a dot")
	var body strings.Builder
	for {
		line, err := s.in.ReadString('\n')
		if err != nil || line == ".\r\n" {
			break
		}
		body.WriteString(line)
	}
	s.fake.mu.Lock()
	s.fake.delivered = body.String()
	s.fake.mu.Unlock()
	s.reply("250 queued")
}

// testCertificate returns a self-signed certificate for localhost and 127.0.0.1, and a pool that trusts it.
func testCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}
