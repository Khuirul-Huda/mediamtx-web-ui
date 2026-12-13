package codecs

import "strings"

// VideoSource is one video codec the matrix publishes, as an ffmpeg encoder and its options.
type VideoSource struct {
	ID      string
	Label   string
	Codec   string
	Options []string
}

// AudioSource is one audio codec the matrix publishes. SampleRate and Channels are the input the encoder takes.
type AudioSource struct {
	ID         string
	Label      string
	Codec      string
	Options    []string
	SampleRate int
	Channels   int
}

// Protocol is a way a source reaches MediaMTX.
type Protocol struct {
	ID    string
	Label string
}

// Combo is one publish run: a protocol and the tracks it carries. Video is nil for audio-only runs.
type Combo struct {
	Protocol Protocol
	Video    *VideoSource
	Audio    []AudioSource
}

// Protocols lists the publish protocols the matrix exercises. WebRTC (WHIP) is not here: ffmpeg 6.1 has no WHIP muxer.
var Protocols = []Protocol{protocolRTSP, protocolRTMP, protocolSRT}

var (
	protocolRTSP = Protocol{ID: "rtsp", Label: "RTSP (TCP)"}
	protocolRTMP = Protocol{ID: "rtmp", Label: "RTMP"}
	protocolSRT  = Protocol{ID: "srt", Label: "SRT (MPEG-TS)"}
)

const (
	matrixPathPrefix = "matrix"
	noTrack          = "none"
	trackSeparator   = "__"
)

var videoSources = []VideoSource{
	{ID: "h264-baseline", Label: "H.264 baseline", Codec: "libx264",
		Options: []string{"-profile:v", "baseline", "-preset", "ultrafast", "-bf", "0", "-pix_fmt", "yuv420p"}},
	{ID: "h264-high", Label: "H.264 high (B-frames)", Codec: "libx264",
		Options: []string{"-profile:v", "high", "-preset", "veryfast", "-bf", "2", "-pix_fmt", "yuv420p"}},
	{ID: "h265", Label: "H.265", Codec: "libx265",
		Options: []string{"-preset", "ultrafast", "-pix_fmt", "yuv420p"}},
	{ID: "vp8", Label: "VP8", Codec: "libvpx",
		Options: []string{"-deadline", "realtime", "-cpu-used", "8", "-b:v", "500k"}},
	{ID: "vp9", Label: "VP9", Codec: "libvpx-vp9",
		Options: []string{"-deadline", "realtime", "-cpu-used", "8", "-b:v", "500k"}},
	{ID: "av1", Label: "AV1", Codec: "libaom-av1",
		Options: []string{"-usage", "realtime", "-cpu-used", "8", "-b:v", "0", "-crf", "40", "-pix_fmt", "yuv420p"}},
	{ID: "mjpeg", Label: "MJPEG", Codec: "mjpeg",
		Options: []string{"-q:v", "5", "-pix_fmt", "yuvj420p"}},
	{ID: "mpeg4", Label: "MPEG-4 part 2", Codec: "mpeg4",
		Options: []string{"-q:v", "5", "-pix_fmt", "yuv420p"}},
	{ID: "mpeg2", Label: "MPEG-2", Codec: "mpeg2video",
		Options: []string{"-q:v", "5", "-bf", "0", "-pix_fmt", "yuv420p"}},
}

var audioSources = []AudioSource{
	{ID: "aac", Label: "AAC", Codec: "aac", Options: []string{"-b:a", "64k"}, SampleRate: 48000, Channels: 1},
	{ID: "opus", Label: "Opus", Codec: "libopus", Options: []string{"-b:a", "64k"}, SampleRate: 48000, Channels: 1},
	{ID: "pcma", Label: "G.711 A-law", Codec: "pcm_alaw", SampleRate: 8000, Channels: 1},
	{ID: "pcmu", Label: "G.711 µ-law", Codec: "pcm_mulaw", SampleRate: 8000, Channels: 1},
	{ID: "g722", Label: "G.722", Codec: "g722", SampleRate: 16000, Channels: 1},
	{ID: "mp3", Label: "MP3", Codec: "libmp3lame", Options: []string{"-b:a", "64k"}, SampleRate: 44100, Channels: 1},
	{ID: "mp2", Label: "MP2", Codec: "mp2", Options: []string{"-b:a", "64k"}, SampleRate: 48000, Channels: 1},
	{ID: "ac3", Label: "AC-3", Codec: "ac3", Options: []string{"-b:a", "128k"}, SampleRate: 48000, Channels: 1},
}

// twoAudioVideoID and twoAudioIDs name the single run that carries two audio tracks.
const twoAudioVideoID = "h264-high"

var twoAudioIDs = []string{"aac", "opus"}

// Combos returns every publish run of the matrix for every protocol.
func Combos() []Combo {
	var all []Combo
	for _, protocol := range Protocols {
		all = append(all, protocolCombos(protocol)...)
	}
	return all
}

// protocolCombos returns the 90 runs for one protocol: video x audio, video only, audio only, and two audio tracks.
func protocolCombos(protocol Protocol) []Combo {
	combos := make([]Combo, 0, len(videoSources)*len(audioSources)+len(videoSources)+len(audioSources)+1)
	for i := range videoSources {
		for j := range audioSources {
			combos = append(combos, Combo{Protocol: protocol, Video: &videoSources[i], Audio: []AudioSource{audioSources[j]}})
		}
	}
	for i := range videoSources {
		combos = append(combos, Combo{Protocol: protocol, Video: &videoSources[i]})
	}
	for j := range audioSources {
		combos = append(combos, Combo{Protocol: protocol, Audio: []AudioSource{audioSources[j]}})
	}
	return append(combos, Combo{Protocol: protocol, Video: findVideo(twoAudioVideoID), Audio: twoAudio()})
}

// twoAudio returns the two audio tracks of the two-track run.
func twoAudio() []AudioSource {
	tracks := make([]AudioSource, 0, len(twoAudioIDs))
	for _, id := range twoAudioIDs {
		tracks = append(tracks, findAudio(id))
	}
	return tracks
}

// findVideo returns the video source with the given ID. It panics on an unknown ID, which is a programming error.
func findVideo(id string) *VideoSource {
	for i := range videoSources {
		if videoSources[i].ID == id {
			return &videoSources[i]
		}
	}
	panic("unknown video source " + id)
}

// findAudio returns the audio source with the given ID. It panics on an unknown ID, which is a programming error.
func findAudio(id string) AudioSource {
	for _, source := range audioSources {
		if source.ID == id {
			return source
		}
	}
	panic("unknown audio source " + id)
}

// PathName is the MediaMTX path a run publishes to, unique across the matrix.
func (c Combo) PathName() string {
	return strings.Join([]string{matrixPathPrefix, c.Protocol.ID, c.trackID()}, "/")
}

// trackID names the tracks of a run, for example "h264-high__aac-opus".
func (c Combo) trackID() string {
	video := noTrack
	if c.Video != nil {
		video = c.Video.ID
	}
	ids := make([]string, 0, len(c.Audio))
	for _, a := range c.Audio {
		ids = append(ids, a.ID)
	}
	audio := noTrack
	if len(ids) > 0 {
		audio = strings.Join(ids, "-")
	}
	return video + trackSeparator + audio
}

// trackCount is the number of tracks the run sends: its video track, if any, and its audio tracks.
func (c Combo) trackCount() int {
	count := len(c.Audio)
	if c.Video != nil {
		count++
	}
	return count
}

// videoLabel is the human name of the run's video track, or noTrack.
func (c Combo) videoLabel() string {
	if c.Video == nil {
		return noTrack
	}
	return c.Video.Label
}

// audioLabel is the human names of the run's audio tracks, joined with " + ", or noTrack.
func (c Combo) audioLabel() string {
	if len(c.Audio) == 0 {
		return noTrack
	}
	labels := make([]string, 0, len(c.Audio))
	for _, a := range c.Audio {
		labels = append(labels, a.Label)
	}
	return strings.Join(labels, " + ")
}
