package codecs

import "testing"

func TestRecorderMessageReturnsTheLastRecorderLineOfThePath(t *testing.T) {
	// Arrange
	logText := "2026/12/13 06:00:11 WAR [path vp8only] [recorder] no supported tracks found, skipping recording\n" +
		"2026/12/13 06:00:11 INF [path vp8only] stream is available and online\n" +
		"2026/12/13 06:00:12 WAR [path vp8only2] [recorder] another path's line\n"

	// Act
	got := recorderMessage(logText, "vp8only")

	// Assert
	if want := "no supported tracks found, skipping recording"; got != want {
		t.Fatalf("recorderMessage() = %q, want %q", got, want)
	}
}

func TestRecorderMessageIsEmptyWhenThePathHasNoRecorderLine(t *testing.T) {
	// Arrange
	logText := "2026/12/13 06:00:11 INF [path other] [recorder] line for another path\n"

	// Act
	got := recorderMessage(logText, "vp8only")

	// Assert
	if got != "" {
		t.Fatalf("recorderMessage() = %q, want empty", got)
	}
}

func TestRecorderMessagePrefersTheWarningOverLaterInfoLines(t *testing.T) {
	// Arrange
	logText := "2026/12/13 06:00:11 WAR [path vp8only] [recorder] no supported tracks found, skipping recording\n" +
		"2026/12/13 06:00:13 INF [path vp8only] [recorder] recording stopped\n"

	// Act
	got := recorderMessage(logText, "vp8only")

	// Assert
	if want := "no supported tracks found, skipping recording"; got != want {
		t.Fatalf("recorderMessage() = %q, want the warning %q", got, want)
	}
}
