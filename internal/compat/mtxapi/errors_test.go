package mtxapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// promptError bounds how quickly a call to a stopped or silent MediaMTX must fail.
const promptError = 5 * time.Second

// TestUnknownPathNamesReturnErrNotFound proves that the get, config get and config delete calls
// for a path that does not exist return the client's ErrNotFound.
func TestUnknownPathNamesReturnErrNotFound(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)

	_, pathErr := client.Path(ctx, "cam/none")
	_, confErr := client.PathConfig(ctx, "cam/none")
	deleteErr := client.DeletePathConfig(ctx, "cam/none")

	for name, err := range map[string]error{"Path": pathErr, "PathConfig": confErr, "DeletePathConfig": deleteErr} {
		if !isNotFound(err) {
			t.Errorf("%s error = %v, want ErrNotFound", name, err)
		}
	}
}

// TestInvalidConfigValueIsRejectedWithMediaMTXsMessage proves that a config value MediaMTX cannot
// accept is a 400 whose message names the problem.
func TestInvalidConfigValueIsRejectedWithMediaMTXsMessage(t *testing.T) {
	srv := startServer(t, "")

	err := srv.client().AddPathConfig(requestContext(t), "cam/bad", json.RawMessage(`{"source":"bogus"}`))

	if apiStatus(err) != http.StatusBadRequest || !strings.Contains(apiMessage(err), "unsupported source type") {
		t.Fatalf("error = %v (status %d), want a 400 naming the unsupported source type", err, apiStatus(err))
	}
}

// TestDuplicateAddIsRejectedAsAnAPIError proves that adding a path config that already exists is
// a 400 with "path already exists", and leaves the existing config in place.
func TestDuplicateAddIsRejectedAsAnAPIError(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	mustNoError(t, client.AddPathConfig(ctx, "cam/dup", json.RawMessage(`{"source":"publisher","maxReaders":2}`)))

	err := client.AddPathConfig(ctx, "cam/dup", json.RawMessage(`{"maxReaders":8}`))

	if apiStatus(err) != http.StatusBadRequest || apiMessage(err) != "path already exists" {
		t.Fatalf("error = %v, want a 400 with 'path already exists'", err)
	}
	if got := pathConfig(t, srv, "cam/dup")["maxReaders"]; got != float64(2) {
		t.Fatalf("maxReaders = %v, want the original 2", got)
	}
}

// TestStoppedServerReturnsAnErrorPromptly proves that a call to a MediaMTX that has stopped returns
// an error at once instead of hanging.
func TestStoppedServerReturnsAnErrorPromptly(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	srv.stop(t)
	ctx, cancel := context.WithTimeout(context.Background(), promptError)
	defer cancel()

	start := time.Now()
	_, err := client.Info(ctx)

	if err == nil {
		t.Fatal("Info against a stopped MediaMTX returned no error")
	}
	if elapsed := time.Since(start); elapsed > promptError {
		t.Fatalf("error took %s, want under %s", elapsed, promptError)
	}
}

// TestSilentServerIsCutOffByTheContextDeadline proves that a server that never answers is left
// behind when the caller's context deadline passes, with an error that says so.
func TestSilentServerIsCutOffByTheContextDeadline(t *testing.T) {
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(silent.Close)
	client := mtx.New(mtx.Endpoints{API: silent.URL, Playback: silent.URL, WebRTC: silent.URL, Metrics: silent.URL},
		mtx.Credentials{}, silent.Client())
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	_, err := client.Info(ctx)

	if err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("error = %v, want a context deadline error", err)
	}
}
