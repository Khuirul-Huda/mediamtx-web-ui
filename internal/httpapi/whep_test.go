package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// whepAnswer builds a MediaMTX answer with the headers WHEP relays.
func whepAnswer(status int, location string) *http.Response {
	header := http.Header{}
	header.Set("Content-Type", "application/sdp")
	header.Set("ETag", `"v1"`)
	header.Set("Accept-Patch", "application/trickle-ice-sdpfrag")
	header.Set("Location", location)
	header.Add("Link", `<stun:a>; rel="ice-server"`)
	header.Add("Link", `<stun:b>; rel="ice-server"`)
	header.Set("X-Upstream-Secret", "not relayed")
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader("v=0 answer")),
	}
}

func TestWHEPPostRewritesLocationAndRelaysHeaders(t *testing.T) {
	fake := &mediaFakeMTX{whepResp: whepAnswer(http.StatusCreated, "/whep/abc-123")}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodPost, "/api/v1/live/front/cam/whep",
		strings.NewReader("v=0 offer")), map[string]string{"rest": "front/cam/whep"})
	req.Header.Set("Content-Type", "application/sdp")

	rec := serve(s.handleWHEP, req)

	assertAnswer(t, rec, http.StatusCreated, "v=0 answer")
	if got := rec.Header().Get("Location"); got != "/api/v1/live/front/cam/whep/abc-123" {
		t.Errorf("Location = %q, want rewritten to /api/v1/live/front/cam/whep/abc-123", got)
	}
	if got := rec.Header().Values("Link"); len(got) != 2 {
		t.Errorf("Link values = %v, want both relayed", got)
	}
	if rec.Header().Get("ETag") != `"v1"` || rec.Header().Get("Accept-Patch") == "" {
		t.Errorf("ETag or Accept-Patch not relayed: %v", rec.Header())
	}
	if rec.Header().Get("X-Upstream-Secret") != "" {
		t.Errorf("unexpected upstream header relayed")
	}
	if fake.whepReq.Method != http.MethodPost || fake.whepReq.Path != "front/cam" || fake.whepReq.Session != "" {
		t.Errorf("WHEP request = %+v, want POST for front/cam without session", fake.whepReq)
	}
	if fake.whepReq.ContentType != "application/sdp" || string(fake.whepBody) != "v=0 offer" {
		t.Errorf("content type or offer not forwarded: %+v body %q", fake.whepReq, fake.whepBody)
	}
}

func TestWHEPPatchRoutesSessionAndForwardsIfMatch(t *testing.T) {
	fake := &mediaFakeMTX{whepResp: &http.Response{StatusCode: http.StatusNoContent, Header: http.Header{}, Body: http.NoBody}}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodPatch, "/api/v1/live/front/whep/sess-1", strings.NewReader("a=cand")),
		map[string]string{"rest": "front/whep/sess-1"})
	req.Header.Set("If-Match", `"v1"`)

	rec := serve(s.handleWHEP, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	want := mtx.WHEPRequest{Method: http.MethodPatch, Path: "front", Session: "sess-1", IfMatch: `"v1"`}
	got := fake.whepReq
	if got.Method != want.Method || got.Path != want.Path || got.Session != want.Session || got.IfMatch != want.IfMatch {
		t.Errorf("WHEP request = %+v, want %+v", got, want)
	}
}

func TestWHEPDeleteRoutesSessionAndRelaysStatus(t *testing.T) {
	fake := &mediaFakeMTX{whepResp: &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody}}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodDelete, "/api/v1/live/front/whep/sess-1", nil),
		map[string]string{"rest": "front/whep/sess-1"})

	rec := serve(s.handleWHEP, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want relayed 200", rec.Code)
	}
	if fake.whepReq.Method != http.MethodDelete || fake.whepReq.Session != "sess-1" {
		t.Errorf("WHEP request = %+v, want DELETE of sess-1", fake.whepReq)
	}
}

func TestWHEPRejectsWrongShapeOrSessionWith404(t *testing.T) {
	tests := []struct {
		name   string
		method string
		rest   string
	}{
		{name: "POST without the whep segment", method: http.MethodPost, rest: "front"},
		{name: "PATCH without a session", method: http.MethodPatch, rest: "front/whep"},
		{name: "DELETE with a session containing a dot", method: http.MethodDelete, rest: "front/whep/bad.session"},
		{name: "session longer than 64 characters", method: http.MethodPatch, rest: "front/whep/" + strings.Repeat("a", 65)},
		{name: "POST with a session", method: http.MethodPost, rest: "front/whep/sess-1"},
		{name: "empty path name", method: http.MethodPost, rest: "/whep"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &mediaFakeMTX{}
			s := newMediaServer(t, fake)
			req := withPathValues(httptest.NewRequest(tt.method, "/api/v1/live/x", nil),
				map[string]string{"rest": tt.rest})

			rec := serve(s.handleWHEP, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if fake.whepReq.Method != "" {
				t.Errorf("request reached MediaMTX: %+v", fake.whepReq)
			}
		})
	}
}

func TestWHEPRefusesDeclaredBodyOverLimitWithoutForwarding(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	big := strings.Repeat("a", maxWHEPBody+1)
	req := withPathValues(httptest.NewRequest(http.MethodPost, "/api/v1/live/front/whep", strings.NewReader(big)),
		map[string]string{"rest": "front/whep"})

	rec := serve(s.handleWHEP, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
	if fake.whepReq.Method != "" {
		t.Errorf("oversized offer reached MediaMTX")
	}
}
