package mtx_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtxtest"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/spans"
)

const (
	integrationPath = "cam/front"
	recordWait      = 7 * time.Second // more than three 2 s segments
	requestTimeout  = 10 * time.Second
)

func realClient(t *testing.T) (*mtx.Client, *mtxtest.Instance) {
	t.Helper()
	inst := mtxtest.Start(t, mtxtest.Options{})
	client := mtx.New(mtx.Endpoints{API: inst.API, Playback: inst.Playback, WebRTC: inst.WebRTC, Metrics: inst.Metrics},
		mtx.Credentials{}, &http.Client{Timeout: requestTimeout})
	return client, inst
}

func TestRealMediaMTXReportsPublishedPathAndClient(t *testing.T) {
	client, inst := realClient(t)
	inst.Publish(t, integrationPath)
	ctx := context.Background()

	path, err := client.Path(ctx, integrationPath)
	if err != nil {
		t.Fatal(err)
	}
	conns, err := client.Clients(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !path.Online || path.Source == nil || len(path.Tracks) != 2 {
		t.Fatalf("path = %+v, want online with a source and 2 tracks", path)
	}
	if len(conns) != 1 || conns[0].Kind != mtx.KindRTSPSession || conns[0].Path != integrationPath {
		t.Fatalf("clients = %+v, want one rtsp session on %s", conns, integrationPath)
	}
}

func TestRealMediaMTXKickDisconnectsPublisher(t *testing.T) {
	client, inst := realClient(t)
	inst.Publish(t, integrationPath)
	ctx := context.Background()
	conns, err := client.Clients(ctx)
	if err != nil || len(conns) == 0 {
		t.Fatalf("clients = %v, %v", conns, err)
	}

	err = client.Kick(ctx, conns[0].Kind, conns[0].ID)

	if err != nil {
		t.Fatal(err)
	}
	path, err := client.Path(ctx, integrationPath)
	if err == nil && path.Online {
		t.Fatal("path still online after the publisher was kicked")
	}
}

func TestRealMediaMTXPlaybackListJoinsContiguousSegments(t *testing.T) {
	client, inst := realClient(t)
	inst.Publish(t, integrationPath)
	time.Sleep(recordWait)
	ctx := context.Background()
	start := time.Now().Add(-time.Hour)

	recordings, err := client.Recordings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	segments, err := client.PlaybackList(ctx, mtx.Range{Path: integrationPath, Start: start, End: time.Now()})
	if err != nil {
		t.Fatal(err)
	}

	if len(recordings) != 1 || len(recordings[0].Segments) < 3 {
		t.Fatalf("recordings = %+v, want at least 3 segment files", recordings)
	}
	if len(segments) != 1 {
		t.Fatalf("playback list = %+v, want the server to join contiguous files into 1 entry", segments)
	}
	joined := spans.Join([]spans.Segment{{Start: segments[0].Start, Duration: segments[0].Duration}}, spans.DefaultTolerance)
	if len(joined) != 1 || joined[0].End.Sub(joined[0].Start) < 4*time.Second {
		t.Fatalf("spans = %+v, want one span of at least 4 s", joined)
	}
}

func TestRealMediaMTXPlaybackServesVideoAcrossSegments(t *testing.T) {
	client, inst := realClient(t)
	inst.Publish(t, integrationPath)
	time.Sleep(recordWait)
	ctx := context.Background()
	segments, err := client.PlaybackList(ctx, mtx.Range{Path: integrationPath, Start: time.Now().Add(-time.Hour), End: time.Now()})
	if err != nil || len(segments) == 0 {
		t.Fatalf("playback list = %v, %v", segments, err)
	}

	resp, err := client.OpenPlayback(ctx, mtx.PlaybackRequest{Path: integrationPath, Start: segments[0].Start,
		Duration: segments[0].Duration, Format: "mp4"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		t.Fatal(err)
	}
	if len(body) < 8 || string(body[4:8]) != "ftyp" {
		t.Fatalf("playback body does not start with an MP4 ftyp box (%d bytes)", len(body))
	}
}

func TestRealMediaMTXPathConfigLifecycle(t *testing.T) {
	client, _ := realClient(t)
	ctx := context.Background()
	conf := json.RawMessage(`{"source":"publisher","record":false}`)

	addErr := client.AddPathConfig(ctx, "lobby/door", conf)
	patchErr := client.PatchPathConfig(ctx, "lobby/door", json.RawMessage(`{"record":true}`))
	got, getErr := client.PathConfig(ctx, "lobby/door")
	deleteErr := client.DeletePathConfig(ctx, "lobby/door")
	_, missingErr := client.PathConfig(ctx, "lobby/door")

	for name, err := range map[string]error{"add": addErr, "patch": patchErr, "get": getErr, "delete": deleteErr} {
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var parsed struct{ Record bool }
	if err := json.Unmarshal(got, &parsed); err != nil || !parsed.Record {
		t.Fatalf("patched config = %s, want record true", got)
	}
	if !errors.Is(missingErr, mtx.ErrNotFound) {
		t.Fatalf("after delete: %v, want ErrNotFound", missingErr)
	}
}

func TestRealMediaMTXAddingExistingPathConfigIsAnAPIError(t *testing.T) {
	client, _ := realClient(t)
	ctx := context.Background()
	conf := json.RawMessage(`{"source":"publisher"}`)
	if err := client.AddPathConfig(ctx, "dup", conf); err != nil {
		t.Fatal(err)
	}

	err := client.AddPathConfig(ctx, "dup", conf)

	var apiErr mtx.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("second add = %v, want an APIError", err)
	}
	t.Logf("MediaMTX answers a duplicate add with %d %q", apiErr.Status, apiErr.Message)
}

func TestRealMediaMTXMetricsAndInfo(t *testing.T) {
	client, _ := realClient(t)
	ctx := context.Background()

	info, infoErr := client.Info(ctx)
	metrics, metricsErr := client.Metrics(ctx)

	if infoErr != nil || info.Version == "" {
		t.Fatalf("info = %+v, %v", info, infoErr)
	}
	if metricsErr != nil || len(metrics) == 0 {
		t.Fatalf("metrics: %d bytes, %v", len(metrics), metricsErr)
	}
}

// TestRealMediaMTXKeepsAPIPathConfigOutOfConfigFile records open check T1:
// MediaMTX v1.22 applies API config changes in memory only, so mtx-ui must
// re-apply managed channels after a MediaMTX restart.
func TestRealMediaMTXKeepsAPIPathConfigOutOfConfigFile(t *testing.T) {
	client, inst := realClient(t)
	ctx := context.Background()
	if err := client.AddPathConfig(ctx, "persist/check", json.RawMessage(`{"source":"publisher"}`)); err != nil {
		t.Fatal(err)
	}

	file, err := os.ReadFile(filepath.Join(inst.Dir, "mediamtx.yml"))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(file), "persist/check") {
		t.Fatal("MediaMTX wrote the API-added path to its config file; revisit channel reconciliation")
	}
}
