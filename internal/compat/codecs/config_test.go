package codecs

import (
	"strings"
	"testing"
)

func TestServerConfigEnablesEveryIngestProtocolAndRecordsOneSecondSegments(t *testing.T) {
	// Arrange
	ports := serverPorts{API: "127.0.0.1:9997", Playback: "127.0.0.1:9996", RTSP: "127.0.0.1:8554",
		RTMP: "127.0.0.1:1935", SRT: "127.0.0.1:8890", RecordPath: "/tmp/rec/%path/%Y"}

	// Act
	yml := serverConfig(ports)

	// Assert
	for _, want := range []string{"rtsp: yes", "rtmp: yes", "srt: yes", "recordFormat: fmp4",
		"recordSegmentDuration: 1s", "record: yes", "rtspTransports: [tcp]", "srtAddress: 127.0.0.1:8890", "moq: no"} {
		if !strings.Contains(yml, want) {
			t.Fatalf("config lacks %q:\n%s", want, yml)
		}
	}
}
