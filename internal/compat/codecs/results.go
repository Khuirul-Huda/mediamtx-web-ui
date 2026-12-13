package codecs

import (
	"fmt"
	"regexp"
	"strings"
)

// state is the outcome of one stage of a run.
type state int

const (
	stateNotRun state = iota
	statePassed
	stateFailed
)

// outcome is the result of one stage: passed, failed with a reason, or not run.
type outcome struct {
	state  state
	detail string
}

// passed, failed and notRun build the three outcomes a stage can have.
func passed(detail string) outcome { return outcome{state: statePassed, detail: detail} }
func failed(reason string) outcome { return outcome{state: stateFailed, detail: reason} }
func notRun() outcome              { return outcome{state: stateNotRun} }

// String renders the outcome for the results table.
func (o outcome) String() string {
	switch o.state {
	case statePassed:
		if o.detail == "" {
			return "ok"
		}
		return "ok (" + o.detail + ")"
	case stateFailed:
		return "FAIL: " + o.detail
	default:
		return "n/a"
	}
}

// runResult is everything one run measured, stage by stage.
type runResult struct {
	Combo        Combo
	Publish      outcome
	Tracks       []string
	RecordFMP4   outcome
	RecordMPEGTS outcome
	Playback     outcome
}

// tableHeader and tableSeparator are the first two lines of the results table.
var tableHeader = []string{"protocol", "video", "audio", "publish", "tracks", "record fmp4", "record mpegts", "playback"}

// renderTable formats the runs as a Markdown table, one row per run.
func renderTable(results []runResult) string {
	var b strings.Builder
	writeRow(&b, tableHeader)
	writeRow(&b, separatorCells())
	for _, r := range results {
		writeRow(&b, r.cells())
	}
	return b.String()
}

// cells returns the table cells of one run, in tableHeader order.
func (r runResult) cells() []string {
	return []string{r.Combo.Protocol.ID, r.Combo.videoLabel(), r.Combo.audioLabel(), r.Publish.String(), r.tracksCell(),
		r.RecordFMP4.String(), r.RecordMPEGTS.String(), r.Playback.String()}
}

// tracksCell lists the track codecs MediaMTX reported. When fewer tracks showed up than ffmpeg sent, it says so.
func (r runResult) tracksCell() string {
	list := strings.Join(r.Tracks, ", ")
	sent := r.Combo.trackCount()
	if r.Publish.state != statePassed || len(r.Tracks) == sent {
		return list
	}
	return fmt.Sprintf("%s (%d of %d sent)", list, len(r.Tracks), sent)
}

// writeRow appends one Markdown table row.
func writeRow(b *strings.Builder, cells []string) {
	b.WriteString("|")
	for _, cell := range cells {
		fmt.Fprintf(b, " %s |", cell)
	}
	b.WriteString("\n")
}

// separatorCells returns the Markdown separator line, one dashed cell per column.
func separatorCells() []string {
	cells := make([]string, len(tableHeader))
	for i := range cells {
		cells[i] = "---"
	}
	return cells
}

// summaryLines is how many ffmpeg error lines a failed run keeps in the table.
const summaryLines = 2

// ffmpegAddressTag matches the object address ffmpeg prints in log prefixes, which changes on every run.
var ffmpegAddressTag = regexp.MustCompile(`\s*@ 0x[0-9a-f]+`)

// errorWords mark a line of ffmpeg output as an error rather than progress.
var errorWords = []string{"error", "could not", "invalid", "unsupported", "not implemented", "bad request",
	"experimental", "failed", "broken"}

// summariseStderr shortens ffmpeg's stderr to its first error lines, or to the last line when no line reads as an
// error. Pipes are replaced so the summary fits in one table cell.
func summariseStderr(stderr string) string {
	lines := nonEmptyLines(stderr)
	if len(lines) == 0 {
		return "no output"
	}
	picked := errorLines(lines)
	if len(picked) == 0 {
		picked = lines[len(lines)-1:]
	}
	if len(picked) > summaryLines {
		picked = picked[:summaryLines]
	}
	cleaned := make([]string, 0, len(picked))
	for _, line := range picked {
		cleaned = append(cleaned, cleanLine(line))
	}
	return strings.Join(cleaned, "; ")
}

// nonEmptyLines splits text into its non-blank lines, trimmed.
func nonEmptyLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// errorLines returns the lines that read as ffmpeg errors, ignoring [info] progress lines.
func errorLines(lines []string) []string {
	var errs []string
	for _, line := range lines {
		if isErrorLine(line) {
			errs = append(errs, line)
		}
	}
	return errs
}

// isErrorLine reports whether line is an ffmpeg error: it has an error word and is not an [info] line.
func isErrorLine(line string) bool {
	if strings.HasPrefix(line, "[info]") {
		return false
	}
	lower := strings.ToLower(line)
	for _, word := range errorWords {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// cleanLine drops the object address from ffmpeg's log prefix and replaces pipes.
func cleanLine(line string) string {
	line = ffmpegAddressTag.ReplaceAllString(line, "")
	return strings.ReplaceAll(line, "|", "/")
}
