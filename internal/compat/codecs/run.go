//go:build codecmatrix

package codecs

import (
	"context"
	"fmt"
	"testing"
	"time"
)

const (
	publishTimeout = 30 * time.Second
	readyInterval  = 100 * time.Millisecond
	fallbackSuffix = "-mpegts"
)

// harness runs the stages of one matrix run against the shared server.
type harness struct {
	t   *testing.T
	srv *server
}

// publishObservation is what one publish showed: its outcome and the track codecs MediaMTX reported while live.
type publishObservation struct {
	outcome outcome
	tracks  []string
}

// runCombo publishes combo, then checks recording and playback for the formats MediaMTX accepted.
// fMP4 is tried first; only a combo whose fMP4 recording fails is published again with mpegts.
func runCombo(t *testing.T, srv *server, combo Combo) runResult {
	t.Helper()
	h := harness{t: t, srv: srv}
	result := runResult{Combo: combo, RecordFMP4: notRun(), RecordMPEGTS: notRun(), Playback: notRun()}
	observed := h.publish(combo, combo.PathName())
	result.Publish, result.Tracks = observed.outcome, observed.tracks
	if observed.outcome.state != statePassed {
		return result
	}
	info, outcome := h.record(combo.PathName(), formatFMP4)
	result.RecordFMP4 = outcome
	if outcome.state == statePassed {
		result.Playback = h.playback(combo.PathName(), info, observed.tracks)
		return result
	}
	h.runMPEGTS(combo, &result)
	return result
}

// runMPEGTS records combo again with mpegts on a separate path, after its fMP4 recording failed.
func (h harness) runMPEGTS(combo Combo, result *runResult) {
	name := combo.PathName() + fallbackSuffix
	if err := h.configureMPEGTS(name); err != nil {
		result.RecordMPEGTS = failed(err.Error())
		return
	}
	observed := h.publish(combo, name)
	if observed.outcome.state != statePassed {
		result.RecordMPEGTS = failed("republish with mpegts: " + observed.outcome.detail)
		return
	}
	info, outcome := h.record(name, formatMPEGTS)
	result.RecordMPEGTS = outcome
	if outcome.state == statePassed {
		result.Playback = h.playback(name, info, observed.tracks)
	}
}

// configureMPEGTS adds a path config that records name as mpegts.
func (h harness) configureMPEGTS(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	conf := []byte(`{"source":"publisher","record":true,"recordFormat":"mpegts","recordSegmentDuration":"1s"}`)
	if err := h.srv.client.AddPathConfig(ctx, name, conf); err != nil {
		return fmt.Errorf("adding mpegts path config: %w", err)
	}
	return nil
}

// publish runs ffmpeg for combo to path until it exits, and reads the live path's tracks while it is online.
func (h harness) publish(combo Combo, path string) publishObservation {
	args := publishArgs(combo, h.srv.addrFor(combo.Protocol), path)
	pub, err := startPublisher(args)
	if err != nil {
		return publishObservation{outcome: failed("starting ffmpeg: " + err.Error())}
	}
	defer pub.kill()
	deadline := time.Now().Add(publishTimeout)
	for time.Now().Before(deadline) {
		select {
		case err := <-pub.done:
			return finishedBeforeReady(err, pub)
		case <-time.After(readyInterval):
		}
		tracks, online := h.liveTracks(path)
		if online {
			return h.awaitExit(pub, tracks)
		}
	}
	return publishObservation{outcome: failed("path not ready within " + publishTimeout.String())}
}

// awaitExit waits for ffmpeg to finish after the path went live and reports the publish outcome.
func (h harness) awaitExit(pub *publisher, tracks []string) publishObservation {
	select {
	case err := <-pub.done:
		return finishedLive(err, pub, tracks)
	case <-time.After(publishTimeout):
		return publishObservation{outcome: failed("ffmpeg still running after " + publishTimeout.String()), tracks: tracks}
	}
}

// finishedBeforeReady converts an ffmpeg exit that came before MediaMTX showed the path.
func finishedBeforeReady(err error, pub *publisher) publishObservation {
	if err != nil {
		return publishObservation{outcome: failed("ffmpeg: " + pub.reason())}
	}
	return publishObservation{outcome: failed("ffmpeg finished before MediaMTX showed the path")}
}

// finishedLive converts an ffmpeg exit after the path was seen online.
func finishedLive(err error, pub *publisher, tracks []string) publishObservation {
	if err != nil {
		return publishObservation{outcome: failed("ffmpeg: " + pub.reason()), tracks: tracks}
	}
	return publishObservation{outcome: passed(""), tracks: tracks}
}

// liveTracks returns the track codecs of path and whether MediaMTX reports it online.
func (h harness) liveTracks(path string) ([]string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	p, err := h.srv.client.Path(ctx, path)
	if err != nil || !p.Online {
		return nil, false
	}
	codecs := make([]string, 0, len(p.Tracks))
	for _, track := range p.Tracks {
		codecs = append(codecs, track.Codec)
	}
	return codecs, true
}
