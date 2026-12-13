package httpapi

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

const (
	maxWHEPBody    = 64 << 10
	whepSegment    = "/whep"
	whepLivePrefix = "/api/v1/live/"
)

// whepSessionPattern is the shape of a session id that MediaMTX issues.
var whepSessionPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// whepTarget is the stream, and for PATCH and DELETE the session, that a WHEP request addresses.
type whepTarget struct {
	path    string
	session string
}

// handleWHEP relays a WHEP offer, trickle ICE or teardown to MediaMTX for one stream.
func (s *Server) handleWHEP(w http.ResponseWriter, r *http.Request) {
	target, ok := parseWHEPTarget(r.Method, r.PathValue("rest"))
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if r.ContentLength > maxWHEPBody {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWHEPBody)
	resp, err := s.cfg.MTX.WHEP(r.Context(), whepRequestFor(r, target))
	if err != nil {
		writeMTXError(w, err)
		return
	}
	defer resp.Body.Close()
	relayWHEP(w, resp, target.path)
}

// parseWHEPTarget splits the rest of a WHEP path at its last /whep and checks the shape for method.
func parseWHEPTarget(method, rest string) (whepTarget, bool) {
	idx := strings.LastIndex(rest, whepSegment)
	if idx <= 0 {
		return whepTarget{}, false
	}
	name := rest[:idx]
	tail := rest[idx+len(whepSegment):]
	if method == http.MethodPost {
		return whepTarget{path: name}, tail == ""
	}
	session, ok := strings.CutPrefix(tail, "/")
	if !ok || !whepSessionPattern.MatchString(session) {
		return whepTarget{}, false
	}
	return whepTarget{path: name, session: session}, true
}

// whepRequestFor builds the MediaMTX request, forwarding only the headers WHEP needs.
func whepRequestFor(r *http.Request, target whepTarget) mtx.WHEPRequest {
	return mtx.WHEPRequest{
		Method:      r.Method,
		Path:        target.path,
		Session:     target.session,
		ContentType: r.Header.Get("Content-Type"),
		IfMatch:     r.Header.Get("If-Match"),
		Body:        r.Body,
	}
}

// relayWHEP sends MediaMTX's status, relayed headers and capped body, with Location rewritten to this API.
func relayWHEP(w http.ResponseWriter, resp *http.Response, path string) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWHEPBody))
	if err != nil {
		writeMTXError(w, err)
		return
	}
	for _, name := range []string{"Content-Type", "ETag", "Accept-Patch"} {
		if value := resp.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	for _, link := range resp.Header.Values("Link") {
		w.Header().Add("Link", link)
	}
	if location := resp.Header.Get("Location"); location != "" {
		w.Header().Set("Location", whepLocation(path, location))
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}

// whepLocation answers the API address of a MediaMTX WHEP session located at location.
func whepLocation(path, location string) string {
	session := location[strings.LastIndex(location, "/")+1:]
	return whepLivePrefix + escapePathSegments(path) + whepSegment + "/" + url.PathEscape(session)
}

// escapePathSegments escapes each / separated segment of a path for use in a URL.
func escapePathSegments(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}
