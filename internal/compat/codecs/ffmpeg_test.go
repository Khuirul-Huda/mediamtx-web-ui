package codecs

import (
	"slices"
	"testing"
)

func TestPublishArgsEncodeVideoWithTheComboCodec(t *testing.T) {
	// Arrange
	combo := Combo{Protocol: protocolRTSP, Video: findVideo("h264-baseline")}

	// Act
	args := publishArgs(combo, "127.0.0.1:8554", combo.PathName())

	// Assert
	if !slices.Contains(args, "libx264") || !slices.Contains(args, "0:v") {
		t.Fatalf("args = %v, want libx264 mapped from input 0", args)
	}
}

func TestPublishArgsMapEachAudioTrackWithItsOwnCodec(t *testing.T) {
	// Arrange
	combo := Combo{Protocol: protocolRTMP, Audio: []AudioSource{findAudio("aac"), findAudio("opus")}}

	// Act
	args := publishArgs(combo, "127.0.0.1:1935", combo.PathName())

	// Assert
	for _, want := range []string{"-c:a:0", "aac", "-c:a:1", "libopus"} {
		if !slices.Contains(args, want) {
			t.Fatalf("args = %v, missing %q", args, want)
		}
	}
}

func TestPublishArgsEndWithTheProtocolOutput(t *testing.T) {
	cases := []struct {
		protocol Protocol
		addr     string
		wantURL  string
		wantMux  string
	}{
		{protocolRTSP, "127.0.0.1:8554", "rtsp://127.0.0.1:8554/matrix/rtsp/none__aac", "rtsp"},
		{protocolRTMP, "127.0.0.1:1935", "rtmp://127.0.0.1:1935/matrix/rtmp/none__aac", "flv"},
		{protocolSRT, "127.0.0.1:8890", "srt://127.0.0.1:8890?streamid=publish:matrix/srt/none__aac", "mpegts"},
	}
	for _, tc := range cases {
		t.Run(tc.protocol.ID, func(t *testing.T) {
			// Arrange
			combo := Combo{Protocol: tc.protocol, Audio: []AudioSource{findAudio("aac")}}

			// Act
			args := publishArgs(combo, tc.addr, combo.PathName())

			// Assert
			if got := args[len(args)-1]; got != tc.wantURL {
				t.Fatalf("output = %q, want %q", got, tc.wantURL)
			}
			if !slices.Contains(args, tc.wantMux) {
				t.Fatalf("args = %v, want muxer %q", args, tc.wantMux)
			}
		})
	}
}

func TestPublishArgsAllowExperimentalRTPForRTSPOutput(t *testing.T) {
	// Arrange
	combo := Combo{Protocol: protocolRTSP, Video: findVideo("vp9")}

	// Act
	args := publishArgs(combo, "127.0.0.1:8554", combo.PathName())

	// Assert
	if i := slices.Index(args, "-strict"); i < 0 || args[i+1] != "experimental" {
		t.Fatalf("args = %v, want -strict experimental before the RTSP output", args)
	}
}
