package codecs

import "testing"

func TestCombosHasNinetyRunsForEachProtocol(t *testing.T) {
	// Arrange
	protocolCount := len(Protocols)

	// Act
	combos := Combos()

	// Assert
	if want := 90 * protocolCount; len(combos) != want {
		t.Fatalf("Combos() = %d runs, want %d (90 per protocol)", len(combos), want)
	}
}

func TestCombosCoverVideoOnlyAudioOnlyAndTwoAudioTracks(t *testing.T) {
	// Arrange
	combos := protocolCombos(protocolRTSP)

	// Act
	var videoOnly, audioOnly, twoAudio int
	for _, c := range combos {
		switch {
		case c.Video != nil && len(c.Audio) == 0:
			videoOnly++
		case c.Video == nil && len(c.Audio) == 1:
			audioOnly++
		case len(c.Audio) == 2:
			twoAudio++
		}
	}

	// Assert
	if videoOnly != len(videoSources) || audioOnly != len(audioSources) || twoAudio != 1 {
		t.Fatalf("video-only %d, audio-only %d, two-audio %d; want %d, %d, 1",
			videoOnly, audioOnly, twoAudio, len(videoSources), len(audioSources))
	}
}

func TestComboPathNamesAreUniqueAcrossProtocols(t *testing.T) {
	// Arrange
	seen := map[string]bool{}

	// Act
	for _, c := range Combos() {
		name := c.PathName()
		if seen[name] {
			t.Fatalf("path name %q used by two runs", name)
		}
		seen[name] = true
	}

	// Assert
	if len(seen) != len(Combos()) {
		t.Fatalf("%d unique names for %d runs", len(seen), len(Combos()))
	}
}

func TestComboPathNameStatesProtocolVideoAndAudio(t *testing.T) {
	// Arrange
	combo := Combo{Protocol: protocolSRT, Video: findVideo("h264-high"), Audio: []AudioSource{findAudio("aac")}}

	// Act
	name := combo.PathName()

	// Assert
	if want := "matrix/srt/h264-high__aac"; name != want {
		t.Fatalf("PathName() = %q, want %q", name, want)
	}
}
