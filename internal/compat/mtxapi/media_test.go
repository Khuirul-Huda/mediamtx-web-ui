package mtxapi

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
)

// testPattern is the ffmpeg input and encoder settings for a small H.264 test stream with a
// keyframe every second, so that record segments close promptly.
var testPattern = []string{
	"-re", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=25",
	"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", "-g", "25",
}

// streamer is a running ffmpeg publisher; stop ends it and waits for the process to exit.
type streamer struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// stop ends the publisher and waits until ffmpeg has exited.
func (s *streamer) stop() {
	s.cancel()
	<-s.done
}

// publish starts an ffmpeg publisher that sends the test pattern to url in the given container
// format. The publisher ends when the test ends.
func publish(t *testing.T, format, url string) *streamer {
	t.Helper()
	requireTool(t, "ffmpeg")
	ctx, cancel := context.WithCancel(context.Background())
	args := append([]string{"-hide_banner", "-loglevel", "error"}, testPattern...)
	args = append(args, "-f", format)
	if format == "rtsp" {
		args = append(args, "-rtsp_transport", "tcp")
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", append(args, url)...)
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("starting ffmpeg: %v", err)
	}
	s := &streamer{cancel: cancel, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(s.done) }()
	t.Cleanup(s.stop)
	return s
}

// publishRTSP publishes the test pattern to path on srv over RTSP.
func publishRTSP(t *testing.T, srv *server, path string) *streamer {
	t.Helper()
	return publish(t, "rtsp", fmt.Sprintf("rtsp://%s/%s", srv.addr.rtsp, path))
}

// publishRTMP publishes the test pattern to path on srv over RTMP.
func publishRTMP(t *testing.T, srv *server, path string) *streamer {
	t.Helper()
	return publish(t, "flv", fmt.Sprintf("rtmp://%s/%s", srv.addr.rtmp, path))
}

// waitOnline waits until MediaMTX reports the path online.
func waitOnline(t *testing.T, srv *server, path string) {
	t.Helper()
	client := srv.client()
	waitFor(t, mediaWait, func() bool {
		p, err := client.Path(context.Background(), path)
		return err == nil && p.Online
	}, path+" did not come online")
}
