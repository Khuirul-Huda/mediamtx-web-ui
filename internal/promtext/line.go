package promtext

import (
	"fmt"
	"strconv"
	"strings"
)

// cursor walks through one exposition line.
type cursor struct {
	s string
	i int
}

// parseSample parses one non-empty sample line: name, optional labels, value, optional timestamp.
func parseSample(line string) (Sample, error) {
	c := &cursor{s: line}
	name := c.readName()
	if name == "" {
		return Sample{}, fmt.Errorf("%w: missing metric name", errMalformed)
	}

	var labels map[string]string
	if c.consume('{') {
		parsed, err := c.readLabels()
		if err != nil {
			return Sample{}, err
		}
		labels = parsed
	}

	value, err := parseValueFields(c.rest())
	if err != nil {
		return Sample{}, err
	}
	return Sample{Name: name, Labels: labels, Value: value}, nil
}

// parseValueFields parses "value" or "value timestamp" and returns the value.
func parseValueFields(rest string) (float64, error) {
	fields := strings.Fields(rest)
	if len(fields) < 1 || len(fields) > 2 {
		return 0, fmt.Errorf("%w: want value and optional timestamp", errMalformed)
	}
	value, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, fmt.Errorf("%w: bad value %q", errMalformed, fields[0])
	}
	if len(fields) == 2 {
		if _, err := strconv.ParseInt(fields[1], 10, 64); err != nil {
			return 0, fmt.Errorf("%w: bad timestamp %q", errMalformed, fields[1])
		}
	}
	return value, nil
}

// readLabels reads label pairs after the opening brace through the closing brace.
func (c *cursor) readLabels() (map[string]string, error) {
	labels := map[string]string{}
	for {
		c.skipSpaces()
		if c.consume('}') {
			return labels, nil
		}
		key, value, err := c.readLabelPair()
		if err != nil {
			return nil, err
		}
		labels[key] = value
		c.skipSpaces()
		if c.consume(',') {
			continue
		}
		if c.consume('}') {
			return labels, nil
		}
		return nil, fmt.Errorf("%w: expected ',' or '}' in labels", errMalformed)
	}
}

// readLabelPair reads one name="value" pair.
func (c *cursor) readLabelPair() (string, string, error) {
	key := c.readName()
	if key == "" {
		return "", "", fmt.Errorf("%w: missing label name", errMalformed)
	}
	c.skipSpaces()
	if !c.consume('=') {
		return "", "", fmt.Errorf("%w: expected '=' after label %q", errMalformed, key)
	}
	c.skipSpaces()
	value, err := c.readQuoted()
	if err != nil {
		return "", "", err
	}
	return key, value, nil
}

// readQuoted reads a double-quoted label value, resolving \\, \" and \n escapes.
func (c *cursor) readQuoted() (string, error) {
	if !c.consume('"') {
		return "", fmt.Errorf("%w: expected '\"' to start label value", errMalformed)
	}
	var b strings.Builder
	for !c.eof() {
		ch := c.next()
		if ch == '"' {
			return b.String(), nil
		}
		if ch != '\\' {
			b.WriteByte(ch)
			continue
		}
		escaped, err := c.readEscape()
		if err != nil {
			return "", err
		}
		b.WriteByte(escaped)
	}
	return "", fmt.Errorf("%w: unterminated label value", errMalformed)
}

// readEscape resolves the character after a backslash inside a label value.
func (c *cursor) readEscape() (byte, error) {
	if c.eof() {
		return 0, fmt.Errorf("%w: dangling escape", errMalformed)
	}
	switch ch := c.next(); ch {
	case '\\', '"':
		return ch, nil
	case 'n':
		return '\n', nil
	default:
		return 0, fmt.Errorf("%w: unknown escape \\%c", errMalformed, ch)
	}
}

// readName reads a metric or label name made of name characters.
func (c *cursor) readName() string {
	start := c.i
	for !c.eof() && isNameChar(c.s[c.i]) {
		c.i++
	}
	return c.s[start:c.i]
}

// isNameChar reports whether b may appear in a metric or label name.
func isNameChar(b byte) bool {
	return b == '_' || b == ':' ||
		(b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// rest returns the unread part of the line and moves to its end.
func (c *cursor) rest() string {
	out := c.s[c.i:]
	c.i = len(c.s)
	return out
}

// eof reports whether the whole line has been read.
func (c *cursor) eof() bool {
	return c.i >= len(c.s)
}

// next returns the next byte and advances past it. The caller checks eof first.
func (c *cursor) next() byte {
	ch := c.s[c.i]
	c.i++
	return ch
}

// consume advances past ch and reports true when ch is the next byte.
func (c *cursor) consume(ch byte) bool {
	if c.eof() || c.s[c.i] != ch {
		return false
	}
	c.i++
	return true
}

// skipSpaces advances past space and tab bytes.
func (c *cursor) skipSpaces() {
	for !c.eof() && (c.s[c.i] == ' ' || c.s[c.i] == '\t') {
		c.i++
	}
}
