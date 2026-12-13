package codecs

import (
	"strings"
	"testing"
)

func TestOutcomeStringShowsStateAndDetail(t *testing.T) {
	cases := []struct {
		outcome outcome
		want    string
	}{
		{passed(""), "ok"},
		{failed("no segments"), "FAIL: no segments"},
		{notRun(), "n/a"},
	}
	for _, tc := range cases {
		// Arrange
		// Act
		got := tc.outcome.String()

		// Assert
		if got != tc.want {
			t.Fatalf("String() = %q, want %q", got, tc.want)
		}
	}
}

func TestTableRowsHaveOneCellPerColumn(t *testing.T) {
	// Arrange
	result := runResult{Combo: Combo{Protocol: protocolRTSP, Video: findVideo("vp8")}}

	// Act
	table := renderTable([]runResult{result})

	// Assert
	lines := strings.Split(strings.TrimSpace(table), "\n")
	if len(lines) != 3 {
		t.Fatalf("table has %d lines, want header, separator and one row", len(lines))
	}
	if got := strings.Count(lines[2], "|"); got != strings.Count(lines[0], "|") {
		t.Fatalf("row has %d pipes, header has %d", got, strings.Count(lines[0], "|"))
	}
}

func TestTrackCellNamesDroppedTracks(t *testing.T) {
	// Arrange
	result := runResult{
		Combo:   Combo{Protocol: protocolSRT, Video: findVideo("av1"), Audio: []AudioSource{findAudio("opus")}},
		Publish: passed(""),
		Tracks:  []string{"Opus"},
	}

	// Act
	cells := result.cells()

	// Assert
	if got, want := cells[4], "Opus (1 of 2 sent)"; got != want {
		t.Fatalf("tracks cell = %q, want %q", got, want)
	}
}

func TestStderrSummaryKeepsErrorLinesNotInfoLines(t *testing.T) {
	// Arrange
	stderr := "[info] consecutive B-frames: 10%\n" +
		"[out#0/flv @ 0x55b415661980] Could not write header (incorrect codec parameters ?): Function not implemented\n" +
		"[info] video:12KiB\n"

	// Act
	got := summariseStderr(stderr)

	// Assert
	want := "[out#0/flv] Could not write header (incorrect codec parameters ?): Function not implemented"
	if got != want {
		t.Fatalf("summariseStderr() = %q, want %q", got, want)
	}
}

func TestStderrSummaryFallsBackToLastLineAndHasNoPipes(t *testing.T) {
	// Arrange
	stderr := "first line | with a pipe\nlast line\n"

	// Act
	got := summariseStderr(stderr)

	// Assert
	if got != "last line" {
		t.Fatalf("summariseStderr() = %q, want the last line", got)
	}
}
