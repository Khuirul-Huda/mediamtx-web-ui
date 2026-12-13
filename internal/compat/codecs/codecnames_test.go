package codecs

import "testing"

func TestTracksMatchWhenProbedCodecsAgreeWithMediaMTX(t *testing.T) {
	cases := []struct {
		name   string
		tracks []string
		probed []string
		match  bool
	}{
		{"video and aac", []string{"H264", "MPEG-4 Audio"}, []string{"h264", "aac"}, true},
		{"g711 plays back as 16-bit pcm", []string{"G711"}, []string{"pcm_s16be"}, true},
		{"g711 is not kept as its own law", []string{"G711"}, []string{"pcm_mulaw"}, false},
		{"mjpeg under its MediaMTX name", []string{"M-JPEG"}, []string{"mjpeg"}, true},
		{"mpeg-2 video under its MediaMTX name", []string{"MPEG-1/2 Video"}, []string{"mpeg2video"}, true},
		{"ac-3 under its MediaMTX name", []string{"AC3"}, []string{"ac3"}, true},
		{"missing track", []string{"H264", "Opus"}, []string{"h264"}, false},
		{"wrong codec", []string{"H265"}, []string{"h264"}, false},
		{"two tracks need two probes", []string{"Opus", "Opus"}, []string{"opus"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			// Act
			got := tracksMatchProbe(tc.tracks, tc.probed)

			// Assert
			if got != tc.match {
				t.Fatalf("tracksMatchProbe(%v, %v) = %v, want %v", tc.tracks, tc.probed, got, tc.match)
			}
		})
	}
}
