package httpapi

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// serveAsset sends one request to a static handler built from assets.
func serveAsset(t *testing.T, assets fstest.MapFS, r *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	static, err := newStaticAssets(assets)
	if err != nil {
		t.Fatalf("newStaticAssets: %v", err)
	}
	rec := httptest.NewRecorder()
	static.ServeHTTP(rec, r)
	return rec
}

func TestNewStaticAssetsFailsWithoutIndexHTML(t *testing.T) {
	assets := fstest.MapFS{"js/app.js": {Data: []byte("x")}}

	_, err := newStaticAssets(assets)

	if err == nil {
		t.Fatal("newStaticAssets succeeded without index.html")
	}
}

func TestStaticRootServesIndexPage(t *testing.T) {
	rec := serveAsset(t, testAssets(), getRequest("/"))

	if rec.Code != http.StatusOK || rec.Body.String() != "<!doctype html><title>mtx-ui</title>" {
		t.Fatalf("status %d body %q, want index.html", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", got)
	}
}

func TestStaticUnknownPathWithoutExtensionServesIndexForSPA(t *testing.T) {
	rec := serveAsset(t, testAssets(), getRequest("/channels/main/edit"))

	if rec.Code != http.StatusOK || rec.Body.String() != "<!doctype html><title>mtx-ui</title>" {
		t.Fatalf("status %d, want the SPA index", rec.Code)
	}
}

func TestStaticMissingAssetWithExtensionIsNotFound(t *testing.T) {
	rec := serveAsset(t, testAssets(), getRequest("/js/missing.js"))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestStaticAssetsWithUnsupportedMethodAreRefused(t *testing.T) {
	rec := serveAsset(t, testAssets(), httptest.NewRequest(http.MethodPost, "/", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestStaticHeadAnswersWithHeadersOnly(t *testing.T) {
	rec := serveAsset(t, testAssets(), httptest.NewRequest(http.MethodHead, "/", nil))

	if rec.Code != http.StatusOK || rec.Header().Get("ETag") == "" {
		t.Fatalf("status %d ETag %q, want 200 with an ETag", rec.Code, rec.Header().Get("ETag"))
	}
}

func TestStaticMatchingIfNoneMatchAnswersNotModified(t *testing.T) {
	first := serveAsset(t, testAssets(), getRequest("/js/app.js"))
	etag := first.Header().Get("ETag")
	r := getRequest("/js/app.js")
	r.Header.Set("If-None-Match", etag)

	rec := serveAsset(t, testAssets(), r)

	if rec.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("304 carried a body of %d bytes", rec.Body.Len())
	}
}

func TestStaticETagIsStrongAndQuoted(t *testing.T) {
	rec := serveAsset(t, testAssets(), getRequest("/js/app.js"))

	etag := rec.Header().Get("ETag")
	if len(etag) < 3 || etag[0] != '"' || etag[len(etag)-1] != '"' || etag[0] == 'W' {
		t.Fatalf("ETag = %q, want a strong quoted tag", etag)
	}
}

func TestStaticGzipBodyWhenClientAcceptsGzip(t *testing.T) {
	want := testAssets()["js/app.js"].Data
	r := getRequest("/js/app.js")
	r.Header.Set("Accept-Encoding", "br, gzip")

	rec := serveAsset(t, testAssets(), r)

	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("Content-Encoding %q Vary %q, want gzip with Vary", rec.Header().Get("Content-Encoding"), rec.Header().Get("Vary"))
	}
	if got := gunzipForTest(t, rec.Body.Bytes()); !bytes.Equal(got, want) {
		t.Fatal("gzip body does not decompress to the original file")
	}
}

func TestStaticPlainBodyWhenClientDoesNotAcceptGzip(t *testing.T) {
	want := testAssets()["js/app.js"].Data

	rec := serveAsset(t, testAssets(), getRequest("/js/app.js"))

	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("Content-Encoding = %q, want none", rec.Header().Get("Content-Encoding"))
	}
	if !bytes.Equal(rec.Body.Bytes(), want) {
		t.Fatal("plain body differs from the file")
	}
}

func TestStaticContentTypeByExtension(t *testing.T) {
	assets := testAssets()
	assets["app.wasm"] = &fstest.MapFile{Data: []byte("\x00asm")}
	assets["style.css"] = &fstest.MapFile{Data: []byte("body{}")}
	assets["fonts/icons.woff"] = &fstest.MapFile{Data: []byte("woff-bytes")}
	cases := []struct {
		path, wantPrefix string
	}{
		{"/app.wasm", "application/wasm"},
		{"/style.css", "text/css"},
		{"/js/app.js", "text/javascript"},
		{"/fonts/ui.woff2", "font/woff2"},
		{"/fonts/icons.woff", "font/woff"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rec := serveAsset(t, assets, getRequest(tc.path))

			if got := rec.Header().Get("Content-Type"); len(got) < len(tc.wantPrefix) || got[:len(tc.wantPrefix)] != tc.wantPrefix {
				t.Fatalf("Content-Type = %q, want prefix %q", got, tc.wantPrefix)
			}
		})
	}
}

func TestStaticSkipsGzipFilesAndTestDirectories(t *testing.T) {
	assets := testAssets()
	assets["js/app.js.gz"] = &fstest.MapFile{Data: []byte("pre-compressed")}
	assets["test/e2e/spec.js"] = &fstest.MapFile{Data: []byte("spec")}

	for _, target := range []string{"/js/app.js.gz", "/test/e2e/spec.js"} {
		rec := serveAsset(t, assets, getRequest(target))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", target, rec.Code)
		}
	}
}

func TestStaticWithoutAssetsAnswersNotFoundForEverything(t *testing.T) {
	static, err := newStaticAssets(nil)
	if err != nil {
		t.Fatalf("newStaticAssets(nil): %v", err)
	}

	rec := httptest.NewRecorder()
	static.ServeHTTP(rec, getRequest("/"))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 with no assets", rec.Code)
	}
}

// gunzipForTest decompresses a gzip body in the test.
func gunzipForTest(t *testing.T, raw []byte) []byte {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("reading gzip body: %v", err)
	}
	return out
}
