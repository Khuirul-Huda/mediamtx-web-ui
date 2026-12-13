package mtx

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"testing"
)

func TestPathsFetchesEveryPage(t *testing.T) {
	// Arrange
	pages := []string{
		`{"itemCount":3,"pageCount":3,"items":[{"name":"cam/a"}]}`,
		`{"itemCount":3,"pageCount":3,"items":[{"name":"cam/b"}]}`,
		`{"itemCount":3,"pageCount":3,"items":[{"name":"cam/c"}]}`,
	}
	log := &requestLog{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		log.record(r)
		expectRoute(t, r, http.MethodGet, "/v3/paths/list")
		index, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || index >= len(pages) || r.URL.Query().Get("itemsPerPage") != "1000" {
			replyText(w, http.StatusBadRequest, "unexpected page request")
			return
		}
		reply(w, http.StatusOK, pages[index])
	})

	// Act
	paths, err := c.Paths(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Paths: %v", err)
	}
	if len(paths) != 3 || paths[0].Name != "cam/a" || paths[2].Name != "cam/c" {
		t.Errorf("paths = %+v, want cam/a, cam/b, cam/c", paths)
	}
	want := []string{
		"GET /v3/paths/list?page=0&itemsPerPage=1000",
		"GET /v3/paths/list?page=1&itemsPerPage=1000",
		"GET /v3/paths/list?page=2&itemsPerPage=1000",
	}
	if got := log.snapshot(); !slices.Equal(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
}

func TestPathSendsSlashedNameWithUnescapedSlash(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/v3/paths/get/cam/front")
		reply(w, http.StatusOK, `{"name":"cam/front"}`)
	})

	// Act
	p, err := c.Path(context.Background(), "cam/front")

	// Assert
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if p.Name != "cam/front" {
		t.Errorf("Name = %q, want cam/front", p.Name)
	}
}

func TestPathDecodesSourceTracksAndByteCounts(t *testing.T) {
	// Arrange
	body := `{"name":"cam/front","confName":"cam/~","available":true,"online":true,
		"onlineTime":"2026-01-02T03:04:05Z","recording":true,"readerCount":2,
		"inboundBytes":1000,"outboundBytes":2000,
		"source":{"type":"rtspSession","id":"abc"},
		"tracks":["H264"],
		"tracks2":[{"codec":"H264","codecProps":null},{"codec":"Opus"}]}`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusOK, body)
	})

	// Act
	p, err := c.Path(context.Background(), "cam/front")

	// Assert
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if p.ConfName != "cam/~" || !p.Online || !p.Available || !p.Recording {
		t.Errorf("flags/conf mismatch: %+v", p)
	}
	if p.OnlineTime == nil || p.OnlineTime.Year() != 2026 {
		t.Errorf("OnlineTime = %v, want 2026", p.OnlineTime)
	}
	if p.Source == nil || p.Source.Type != "rtspSession" || p.Source.ID != "abc" {
		t.Errorf("Source = %+v", p.Source)
	}
	if len(p.Tracks) != 2 || p.Tracks[1].Codec != "Opus" {
		t.Errorf("Tracks = %+v, want H264 and Opus from tracks2", p.Tracks)
	}
	if p.ReaderCount != 2 || p.InboundBytes != 1000 || p.OutboundBytes != 2000 {
		t.Errorf("counters = %+v", p)
	}
}

func TestPathsReturnsErrorOnServerFailure(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		replyText(w, http.StatusInternalServerError, "boom")
	})

	// Act
	_, err := c.Paths(context.Background())

	// Assert
	if err == nil {
		t.Fatal("Paths error = nil, want an error")
	}
}
