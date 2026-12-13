package codecs

import "strconv"

// Synthetic input: small and realtime. The stream lasts five seconds because MediaMTX shows an RTMP path only
// two to three seconds after ffmpeg connects, so a three-second stream can end before the path is visible.
const (
	streamSeconds  = "5"
	testVideoInput = "testsrc2=size=320x240:rate=15:duration=" + streamSeconds
	testAudioTone  = "sine=frequency=440:duration=" + streamSeconds
	keyframeEvery  = "15"
)

// quietFlags keep ffmpeg's output down to errors, so a failed run shows only what went wrong.
var quietFlags = []string{"-hide_banner", "-loglevel", "error", "-nostdin"}

// publishArgs returns the ffmpeg arguments that publish combo to path on addr over its protocol.
func publishArgs(combo Combo, addr, path string) []string {
	args := append(append([]string(nil), quietFlags...), "-re")
	if combo.Video != nil {
		args = append(args, "-f", "lavfi", "-i", testVideoInput)
	}
	for _, a := range combo.Audio {
		args = append(args, "-f", "lavfi", "-i", testAudioTone+":sample_rate="+strconv.Itoa(a.SampleRate))
	}
	args = append(args, outputMaps(combo)...)
	args = append(args, outputEncoders(combo)...)
	return append(args, protocolOutput(combo.Protocol, addr, path)...)
}

// outputMaps selects the video input, when there is one, and each audio input in order.
func outputMaps(combo Combo) []string {
	var maps []string
	next := 0
	if combo.Video != nil {
		maps = append(maps, "-map", "0:v")
		next = 1
	}
	for i := range combo.Audio {
		maps = append(maps, "-map", strconv.Itoa(next+i)+":a")
	}
	return maps
}

// outputEncoders sets the codec and options of the video output and of each audio output.
func outputEncoders(combo Combo) []string {
	var args []string
	if combo.Video != nil {
		args = append(args, "-c:v", combo.Video.Codec, "-g", keyframeEvery)
		args = append(args, combo.Video.Options...)
	}
	for i, a := range combo.Audio {
		args = append(args, "-c:a:"+strconv.Itoa(i), a.Codec, "-ac:a:"+strconv.Itoa(i), strconv.Itoa(a.Channels))
		args = append(args, a.Options...)
	}
	return args
}

// protocolOutput returns the muxer and URL that publish path to addr over protocol.
func protocolOutput(protocol Protocol, addr, path string) []string {
	switch protocol.ID {
	case protocolRTSP.ID:
		return []string{"-strict", "experimental", "-rtsp_transport", "tcp", "-f", "rtsp", "rtsp://" + addr + "/" + path}
	case protocolRTMP.ID:
		return []string{"-f", "flv", "rtmp://" + addr + "/" + path}
	default:
		return []string{"-f", "mpegts", "srt://" + addr + "?streamid=publish:" + path}
	}
}
