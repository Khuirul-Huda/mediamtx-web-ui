// Package promtext parses the subset of the Prometheus text exposition format that MediaMTX emits.
package promtext

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	initialBufBytes = 64 * 1024
	maxLineBytes    = 1 << 20
)

// errMalformed marks a line that does not match the exposition format.
var errMalformed = errors.New("malformed sample line")

// Sample is one metric reading with its labels and value.
type Sample struct {
	Name   string
	Labels map[string]string
	Value  float64
}

// Parse reads an exposition body and returns its samples. Blank lines and comment
// lines starting with '#' are skipped. A malformed line returns an error naming its line number.
func Parse(r io.Reader) ([]Sample, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, initialBufBytes), maxLineBytes)

	samples := []Sample{}
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sample, err := parseSample(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		samples = append(samples, sample)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading exposition: %w", err)
	}
	return samples, nil
}

// Sum returns the total of the values of all samples with the given metric name.
func Sum(samples []Sample, name string) float64 {
	total := 0.0
	for _, s := range samples {
		if s.Name == name {
			total += s.Value
		}
	}
	return total
}

// Filter returns the samples with the given metric name, in their original order.
func Filter(samples []Sample, name string) []Sample {
	out := []Sample{}
	for _, s := range samples {
		if s.Name == name {
			out = append(out, s)
		}
	}
	return out
}
