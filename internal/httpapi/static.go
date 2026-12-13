package httpapi

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
)

const (
	// indexFile is the page served for "/" and for every client-side route.
	indexFile = "index.html"
	// staticETagBytes is how much of the SHA-256 digest a strong ETag keeps.
	staticETagBytes = 16
	// staticCacheControl forces revalidation: file names are not fingerprinted.
	staticCacheControl = "no-cache"
	// testDirectory is skipped so test fixtures never reach the browser.
	testDirectory = "test"
	// gzipSuffix marks pre-compressed files, which are skipped.
	gzipSuffix = ".gz"
)

// staticFile is one web UI file held in memory.
type staticFile struct {
	body        []byte
	gzipped     []byte // nil when the type is not compressed
	contentType string
	etag        string
}

// staticAssets serves the web UI from memory.
type staticAssets struct {
	files map[string]staticFile
}

// newStaticAssets reads every servable file of assets once. It fails when index.html is missing.
// A nil assets FS yields a handler that answers 404 for everything.
func newStaticAssets(assets fs.FS) (*staticAssets, error) {
	if assets == nil {
		return &staticAssets{files: map[string]staticFile{}}, nil
	}
	files, err := loadStaticFiles(assets)
	if err != nil {
		return nil, err
	}
	if _, ok := files[indexFile]; !ok {
		return nil, fmt.Errorf("web assets have no %s", indexFile)
	}
	return &staticAssets{files: files}, nil
}

// loadStaticFiles walks assets and keeps each servable file in memory.
func loadStaticFiles(assets fs.FS) (map[string]staticFile, error) {
	files := make(map[string]staticFile)
	err := fs.WalkDir(assets, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return skipTestDirectory(name, entry)
		}
		if strings.HasSuffix(name, gzipSuffix) {
			return nil
		}
		return addStaticFile(assets, files, name)
	})
	if err != nil {
		return nil, fmt.Errorf("reading web assets: %w", err)
	}
	return files, nil
}

// skipTestDirectory prunes a test directory from the walk and leaves every other directory alone.
func skipTestDirectory(name string, entry fs.DirEntry) error {
	if name != "." && entry.Name() == testDirectory {
		return fs.SkipDir
	}
	return nil
}

// addStaticFile reads one file and records it in files.
func addStaticFile(assets fs.FS, files map[string]staticFile, name string) error {
	raw, err := fs.ReadFile(assets, name)
	if err != nil {
		return fmt.Errorf("reading %s: %w", name, err)
	}
	file, err := newStaticFile(name, raw)
	if err != nil {
		return err
	}
	files[name] = file
	return nil
}

// newStaticFile prepares the content type, ETag and gzip copy of one file.
func newStaticFile(name string, raw []byte) (staticFile, error) {
	ext := path.Ext(name)
	file := staticFile{body: raw, contentType: contentTypeFor(ext), etag: strongETag(raw)}
	if !isCompressible(ext) {
		return file, nil
	}
	gz, err := gzipBytes(raw)
	if err != nil {
		return staticFile{}, fmt.Errorf("compressing %s: %w", name, err)
	}
	file.gzipped = gz
	return file, nil
}

// isCompressible reports whether files with this extension are worth a gzip copy.
func isCompressible(ext string) bool {
	return ext != ".woff" && ext != ".woff2" && ext != ".png"
}

// gzipBytes returns raw compressed as gzip.
func gzipBytes(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		return nil, errors.Join(err, zw.Close())
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// strongETag returns a quoted tag made from the start of the SHA-256 of raw.
func strongETag(raw []byte) string {
	sum := sha256.Sum256(raw)
	return `"` + hex.EncodeToString(sum[:staticETagBytes]) + `"`
}

// contentTypeFor maps a file extension to its content type.
func contentTypeFor(ext string) string {
	switch ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".wasm":
		return "application/wasm"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	}
	return "application/octet-stream"
}

// ServeHTTP answers GET and HEAD for the web UI.
func (a *staticAssets) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	file, ok := a.lookup(assetName(r.URL.Path))
	if !ok {
		http.NotFound(w, r)
		return
	}
	serveStaticFile(w, r, file)
}

// lookup finds the file for name. A name without an extension that is no file is a client-side route and gets the index page.
func (a *staticAssets) lookup(name string) (staticFile, bool) {
	if file, ok := a.files[name]; ok {
		return file, true
	}
	if path.Ext(name) != "" {
		return staticFile{}, false
	}
	file, ok := a.files[indexFile]
	return file, ok
}

// assetName maps a request path onto a key of the file map.
func assetName(urlPath string) string {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		return indexFile
	}
	return name
}

// serveStaticFile writes file, or 304 when the client already holds it, gzipped when the client accepts that.
func serveStaticFile(w http.ResponseWriter, r *http.Request, file staticFile) {
	h := w.Header()
	h.Set("ETag", file.etag)
	h.Set("Cache-Control", staticCacheControl)
	if file.gzipped != nil {
		h.Set("Vary", "Accept-Encoding")
	}
	if etagMatches(r.Header.Get("If-None-Match"), file.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := file.body
	if file.gzipped != nil && acceptsGzip(r) {
		body = file.gzipped
		h.Set("Content-Encoding", "gzip")
	}
	h.Set("Content-Type", file.contentType)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(body)
	}
}

// etagMatches reports whether an If-None-Match header names etag or "*".
func etagMatches(header, etag string) bool {
	for _, candidate := range strings.Split(header, ",") {
		value := strings.TrimSpace(candidate)
		if value == etag || value == "*" {
			return true
		}
	}
	return false
}

// acceptsGzip reports whether the Accept-Encoding header lists gzip.
func acceptsGzip(r *http.Request) bool {
	for _, coding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, _, _ := strings.Cut(strings.TrimSpace(coding), ";")
		if name == "gzip" {
			return true
		}
	}
	return false
}
