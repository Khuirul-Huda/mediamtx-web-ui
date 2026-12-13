package mtxapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// TestInfoReportsTheReleaseUnderTest proves that the info endpoint answers with the pinned
// MediaMTX version and a start time.
func TestInfoReportsTheReleaseUnderTest(t *testing.T) {
	srv := startServer(t, "")

	info, err := srv.client().Info(requestContext(t))

	mustNoError(t, err)
	if info.Version != "v1.22.1" {
		t.Fatalf("version = %q, want v1.22.1", info.Version)
	}
	if info.Started.IsZero() {
		t.Fatal("start time is zero")
	}
}

// TestGlobalConfigPatchChangesOnlyTheGivenField proves that GET and PATCH of the global config
// are raw JSON round trips that touch only the field sent.
func TestGlobalConfigPatchChangesOnlyTheGivenField(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	before := globalConfig(t, srv)

	mustNoError(t, client.PatchGlobalConfig(ctx, json.RawMessage(`{"readTimeout":"11s"}`)))
	srv.waitReady(t) // a global PATCH reloads MediaMTX; its API is briefly down

	after := globalConfig(t, srv)
	if after["readTimeout"] != "11s" {
		t.Fatalf("readTimeout = %v, want 11s", after["readTimeout"])
	}
	assertSameExcept(t, before, after, "readTimeout")
}

// TestPathDefaultsPatchChangesOnlyTheGivenField proves that GET and PATCH of the path defaults
// are raw JSON round trips that touch only the field sent.
func TestPathDefaultsPatchChangesOnlyTheGivenField(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	before := pathDefaults(t, srv)

	mustNoError(t, client.PatchPathDefaults(ctx, json.RawMessage(`{"maxReaders":4}`)))

	after := pathDefaults(t, srv)
	if after["maxReaders"] != float64(4) {
		t.Fatalf("maxReaders = %v, want 4", after["maxReaders"])
	}
	assertSameExcept(t, before, after, "maxReaders")
}

// TestPathsListAndGetReportAPublishedPath proves that paths list and get return the runtime state
// of a publisher's path, and that an unknown name is ErrNotFound.
func TestPathsListAndGetReportAPublishedPath(t *testing.T) {
	srv := startServer(t, "")
	const path = "cam/list"
	publishRTSP(t, srv, path)
	waitOnline(t, srv, path)
	client := srv.client()
	ctx := requestContext(t)

	paths, err := client.Paths(ctx)
	mustNoError(t, err)
	p, err := client.Path(ctx, path)
	mustNoError(t, err)

	if !containsPath(paths, path) {
		t.Fatalf("paths list does not include %s", path)
	}
	if !p.Online || p.Source == nil || p.Source.Type != "rtspSession" {
		t.Fatalf("path = %+v, want online with an rtspSession source", p)
	}
	if _, err := client.Path(ctx, "cam/none"); !isNotFound(err) {
		t.Fatalf("unknown path error = %v, want ErrNotFound", err)
	}
}

// TestMetricsEndpointReturnsPrometheusText proves that the metrics server answers with text that
// names MediaMTX's path metrics.
func TestMetricsEndpointReturnsPrometheusText(t *testing.T) {
	srv := startServer(t, "")

	body, err := srv.client().Metrics(requestContext(t))

	mustNoError(t, err)
	if !strings.Contains(string(body), "paths") {
		t.Fatalf("metrics do not name the paths metric:\n%.300s", body)
	}
}

// containsPath reports whether a list of paths includes the given name.
func containsPath(paths []mtx.Path, name string) bool {
	for _, p := range paths {
		if p.Name == name {
			return true
		}
	}
	return false
}
