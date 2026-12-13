package codecs

import "fmt"

// serverPorts holds the loopback addresses one MediaMTX instance listens on.
type serverPorts struct {
	API, Playback, RTSP, RTMP, SRT, RecordPath string
}

// serverConfig returns the mediamtx.yml that enables the three ingest protocols and records every path as fMP4.
// Everything else MediaMTX offers is switched off so the matrix measures only what it publishes.
func serverConfig(ports serverPorts) string {
	return fmt.Sprintf(`logLevel: info
api: yes
apiAddress: %s
playback: yes
playbackAddress: %s
metrics: no
pprof: no
moq: no
webrtc: no
hls: no
rtsp: yes
rtspTransports: [tcp]
rtspAddress: %s
rtmp: yes
rtmpAddress: %s
srt: yes
srtAddress: %s
pathDefaults:
  source: publisher
  record: yes
  recordFormat: fmp4
  recordSegmentDuration: 1s
  recordPath: %s
paths:
  all_others:
`, ports.API, ports.Playback, ports.RTSP, ports.RTMP, ports.SRT, ports.RecordPath)
}
