package mtx

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// WHEPRequest is one call to the WHEP endpoint of a path.
type WHEPRequest struct {
	Method      string    // POST, PATCH or DELETE only
	Path        string    // MediaMTX path name
	Session     string    // "" for POST; the last Location segment for PATCH and DELETE
	ContentType string    // forwarded when set
	IfMatch     string    // forwarded when set
	Body        io.Reader // may be nil
}

// WHEP sends a WHEP request to MediaMTX and returns its answer as is, whatever the status.
// The caller must close the body of the returned response.
func (c *Client) WHEP(ctx context.Context, req WHEPRequest) (*http.Response, error) {
	if !isWHEPMethod(req.Method) {
		return nil, ErrBadMethod
	}
	resp, err := c.send(ctx, request{
		method: req.Method,
		target: whepURL(c.endpoints.WebRTC, req),
		body:   req.Body,
		header: whepHeader(req),
	})
	if err != nil {
		return nil, fmt.Errorf("sending WHEP %s for %s: %w", req.Method, req.Path, err)
	}
	return resp, nil
}

// whepURL is {webrtc}/{path}/whep for POST and {webrtc}/{path}/whep/{session} otherwise.
func whepURL(base string, req WHEPRequest) string {
	target := base + "/" + escapePath(req.Path) + "/whep"
	if req.Method == http.MethodPost {
		return target
	}
	return target + "/" + url.PathEscape(req.Session)
}

// whepHeader forwards the Content-Type and If-Match headers that are set.
func whepHeader(req WHEPRequest) http.Header {
	header := make(http.Header)
	if req.ContentType != "" {
		header.Set("Content-Type", req.ContentType)
	}
	if req.IfMatch != "" {
		header.Set("If-Match", req.IfMatch)
	}
	return header
}

// isWHEPMethod reports whether method is one the WHEP endpoint accepts.
func isWHEPMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
