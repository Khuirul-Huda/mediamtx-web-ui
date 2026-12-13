package codecs

// probeNames maps each track codec MediaMTX reports to the ffprobe codec_name values it plays back as.
// G.711 is played back as 16-bit big-endian PCM, so both laws map to pcm_s16be.
var probeNames = map[string][]string{
	"H264":           {"h264"},
	"H265":           {"hevc"},
	"VP8":            {"vp8"},
	"VP9":            {"vp9"},
	"AV1":            {"av1"},
	"M-JPEG":         {"mjpeg"},
	"MPEG-4 Video":   {"mpeg4"},
	"MPEG-1/2 Video": {"mpeg2video"},
	"MPEG-4 Audio":   {"aac"},
	"Opus":           {"opus"},
	"MPEG-1/2 Audio": {"mp2", "mp3"},
	"AC3":            {"ac3"},
	"G711":           {"pcm_s16be"},
	"G722":           {"adpcm_g722"},
}

// tracksMatchProbe reports whether every MediaMTX track codec has its own probed codec, and no codec is left over.
func tracksMatchProbe(tracks, probed []string) bool {
	if len(tracks) != len(probed) {
		return false
	}
	remaining := append([]string(nil), probed...)
	for _, track := range tracks {
		index := indexOfAllowed(remaining, probeNames[track])
		if index < 0 {
			return false
		}
		remaining = append(remaining[:index], remaining[index+1:]...)
	}
	return true
}

// indexOfAllowed returns the position in codecs of the first codec in allowed, or -1.
func indexOfAllowed(codecs, allowed []string) int {
	for i, codec := range codecs {
		for _, name := range allowed {
			if codec == name {
				return i
			}
		}
	}
	return -1
}
