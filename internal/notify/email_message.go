package notify

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"slices"
	"strings"
	"time"
)

// messageIDBytes is the random part of a Message-ID.
const messageIDBytes = 16

// mailParts is what an email carries: the sender and recipients as given in the settings, and the text.
type mailParts struct {
	From    string
	To      []string
	Subject string
	Body    string
	SentAt  time.Time
}

// buildMessage returns the RFC 5322 message for m with CRLF line endings. It refuses line breaks in the
// addresses and the subject, so that no header can be added.
func buildMessage(m mailParts) ([]byte, error) {
	if hasControl(m.From) || hasControl(m.Subject) || slices.ContainsFunc(m.To, hasControl) {
		return nil, errLineBreak
	}
	from, err := parseAddress(m.From)
	if err != nil {
		return nil, fmt.Errorf("from address: %w", err)
	}
	id, err := newMessageID(from.Address)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	writeHeader(&b, "Date", m.SentAt.Format(time.RFC1123Z))
	writeHeader(&b, "Message-ID", id)
	writeHeader(&b, "From", m.From)
	writeHeader(&b, "To", strings.Join(m.To, ", "))
	writeHeader(&b, "Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	writeHeader(&b, "MIME-Version", "1.0")
	writeHeader(&b, "Content-Type", "text/plain; charset=utf-8")
	writeHeader(&b, "Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")
	if err := writeBody(&b, m.Body); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// writeHeader writes one header line.
func writeHeader(b *bytes.Buffer, name, value string) {
	b.WriteString(name + ": " + value + "\r\n")
}

// newMessageID returns a unique Message-ID in the domain of the sender address.
func newMessageID(address string) (string, error) {
	var raw [messageIDBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("making a message id: %w", err)
	}
	domain := address[strings.LastIndex(address, "@")+1:]
	return fmt.Sprintf("<%x@%s>", raw, domain), nil
}

// writeBody writes the text body as quoted-printable, which keeps every line short and ASCII.
func writeBody(b *bytes.Buffer, body string) error {
	crlf := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	w := quotedprintable.NewWriter(b)
	if _, err := w.Write([]byte(crlf)); err != nil {
		return fmt.Errorf("writing message body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("closing message body: %w", err)
	}
	return nil
}
