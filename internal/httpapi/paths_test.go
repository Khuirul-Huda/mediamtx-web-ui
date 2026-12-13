package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

func TestPathsListMergesChannelsAndAddsOfflineEntries(t *testing.T) {
	fake := &mediaFakeMTX{paths: []mtx.Path{
		{Name: "cam2", ConfName: "cam2", Online: true, Available: true, Tracks: []mtx.PathTrack{{Codec: "H264"}}},
		{Name: "cam1", ConfName: "cam1"},
	}}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Front", Path: "cam1"})
	seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})

	rec := serve(s.handlePaths, httptest.NewRequest(http.MethodGet, "/api/v1/paths", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got pathList
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding answer: %v", err)
	}
	wantNames := []string{"cam1", "cam2", "hall"}
	if len(got.Items) != len(wantNames) {
		t.Fatalf("got %d paths, want %d", len(got.Items), len(wantNames))
	}
	for i, want := range wantNames {
		if got.Items[i].Name != want {
			t.Fatalf("item %d is %q, want %q", i, got.Items[i].Name, want)
		}
	}
	if got.Items[0].Channel == nil || got.Items[0].Channel.Name != "Front" {
		t.Errorf("cam1 channel = %+v, want Front", got.Items[0].Channel)
	}
	if got.Items[1].Channel != nil {
		t.Errorf("cam2 channel = %+v, want null", got.Items[1].Channel)
	}
	if len(got.Items[1].Tracks) != 1 || got.Items[1].Tracks[0].Codec != "H264" {
		t.Errorf("cam2 tracks = %+v, want H264", got.Items[1].Tracks)
	}
	offline := got.Items[2]
	if offline.Online || offline.Available || offline.Channel == nil || offline.Channel.Name != "Hall" {
		t.Errorf("hall = %+v, want offline entry with channel Hall", offline)
	}
}

func TestPathsListEncodesEmptyTracksAsArray(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})

	rec := serve(s.handlePaths, httptest.NewRequest(http.MethodGet, "/api/v1/paths", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"tracks":[]`) {
		t.Fatalf("body %s has no empty tracks array", rec.Body.String())
	}
}

func TestPathsListAnswers502WhenMediaMTXFails(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{pathsErr: errBoom})

	rec := serve(s.handlePaths, httptest.NewRequest(http.MethodGet, "/api/v1/paths", nil))

	assertAnswer(t, rec, http.StatusBadGateway, `{"error":"MediaMTX is not reachable"}`)
}

func TestPathReturnsOfflineViewWhenMediaMTXLacksPathButChannelExists(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{pathErr: mtx.ErrNotFound})
	seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})
	req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/paths/hall", nil), map[string]string{"name": "hall"})

	rec := serve(s.handlePath, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got pathView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding answer: %v", err)
	}
	if got.Name != "hall" || got.Online || got.Channel == nil || got.Channel.Name != "Hall" {
		t.Errorf("got %+v, want offline hall with channel Hall", got)
	}
}

func TestPathAnswersTheMatchingMediaMTXPath(t *testing.T) {
	fake := &mediaFakeMTX{paths: []mtx.Path{{Name: "cam1", Online: true, Available: true}}}
	s := newMediaServer(t, fake)
	req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/paths/cam1", nil), map[string]string{"name": "cam1"})

	rec := serve(s.handlePath, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got pathView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding answer: %v", err)
	}
	if !got.Online || got.Channel != nil {
		t.Errorf("got %+v, want online cam1 without channel", got)
	}
}

func TestPathAnswers404WhenNeitherMediaMTXNorChannelHasIt(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{pathErr: mtx.ErrNotFound})
	req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/paths/ghost", nil), map[string]string{"name": "ghost"})

	rec := serve(s.handlePath, req)

	assertAnswer(t, rec, http.StatusNotFound, `{"error":"path not found"}`)
}

func TestPathAnswers502WhenMediaMTXIsUnreachable(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{pathErr: errBoom})
	seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})
	req := withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/paths/hall", nil), map[string]string{"name": "hall"})

	rec := serve(s.handlePath, req)

	assertAnswer(t, rec, http.StatusBadGateway, `{"error":"MediaMTX is not reachable"}`)
}
