package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// channelRequest builds a request with a JSON body and the id path value.
func channelRequest(method, body string, values map[string]string) *http.Request {
	req := httptest.NewRequest(method, "/api/v1/channels", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return withPathValues(req, values)
}

// createChannelViaAPI posts body to the create handler and decodes the 201 answer.
func createChannelViaAPI(t *testing.T, s *Server, body string) channelView {
	t.Helper()
	rec := serve(s.handleChannelCreate, channelRequest(http.MethodPost, body, nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var got channelView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding channel: %v", err)
	}
	return got
}

func TestChannelCreateManagedAddsPathConfigAndStoresChannel(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	body := `{"name":"Front","path":"front","source":"rtsp://cam.local/stream","record":false}`

	got := createChannelViaAPI(t, s, body)

	if !reflect.DeepEqual(fake.configCalls, []string{"add:front"}) {
		t.Errorf("config calls = %v, want add:front", fake.configCalls)
	}
	if !got.Managed || got.Source != "rtsp://cam.local/stream" || got.CreatedAt.IsZero() {
		t.Errorf("channel = %+v, want managed with source and timestamps", got)
	}
}

func TestChannelCreateUnmanagedChannelSkipsMediaMTX(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)

	got := createChannelViaAPI(t, s, `{"name":"Hall","path":"hall"}`)

	if len(fake.configCalls) != 0 {
		t.Errorf("config calls = %v, want none", fake.configCalls)
	}
	if got.Managed {
		t.Errorf("channel managed = true, want false")
	}
}

func TestChannelCreatePatchesExistingPathConfig(t *testing.T) {
	fake := &mediaFakeMTX{configs: map[string]json.RawMessage{"front": json.RawMessage(`{"record":true}`)}}
	s := newMediaServer(t, fake)

	createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)

	if !reflect.DeepEqual(fake.configCalls, []string{"patch:front"}) {
		t.Errorf("config calls = %v, want patch:front", fake.configCalls)
	}
}

func TestChannelCreateCompensatesAddedConfigWhenStoreConflicts(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Front", Path: "other"})

	rec := serve(s.handleChannelCreate, channelRequest(http.MethodPost,
		`{"name":"Front","path":"rec","record":true}`, nil))

	assertAnswer(t, rec, http.StatusConflict, `{"error":"a channel with this name or path exists"}`)
	if !reflect.DeepEqual(fake.configCalls, []string{"add:rec", "delete:rec"}) {
		t.Errorf("config calls = %v, want add then compensating delete", fake.configCalls)
	}
}

func TestChannelCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantText string
	}{
		{name: "empty name", body: `{"name":"   ","path":"a"}`, wantText: "name"},
		{name: "name over 64 characters", body: `{"name":"` + strings.Repeat("n", 65) + `","path":"a"}`, wantText: "name"},
		{name: "path with parent segment", body: `{"name":"a","path":"a/../b"}`, wantText: "path"},
		{name: "path with a space", body: `{"name":"a","path":"a b"}`, wantText: "path"},
		{name: "path with a leading slash", body: `{"name":"a","path":"/a"}`, wantText: "path"},
		{name: "path over 128 characters", body: `{"name":"a","path":"` + strings.Repeat("p", 129) + `"}`, wantText: "path"},
		{name: "source with ftp scheme", body: `{"name":"a","path":"a","source":"ftp://h/x"}`, wantText: "source"},
		{name: "source not a URL", body: `{"name":"a","path":"a","source":"cam one"}`, wantText: "source"},
		{name: "description over 500 characters", body: `{"name":"a","path":"a","description":"` + strings.Repeat("d", 501) + `"}`, wantText: "description"},
		{name: "unknown field", body: `{"name":"a","path":"a","owner":"x"}`, wantText: "unknown field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &mediaFakeMTX{}
			s := newMediaServer(t, fake)

			rec := serve(s.handleChannelCreate, channelRequest(http.MethodPost, tt.body, nil))

			assertStatusContains(t, rec, http.StatusBadRequest, tt.wantText)
			if len(fake.configCalls) != 0 {
				t.Errorf("invalid channel reached MediaMTX: %v", fake.configCalls)
			}
		})
	}
}

func TestChannelUpdateMovesManagedPathConfig(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"path":"front2"}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	want := []string{"add:front", "delete:front", "add:front2"}
	if !reflect.DeepEqual(fake.configCalls, want) {
		t.Errorf("config calls = %v, want %v", fake.configCalls, want)
	}
}

func TestChannelUpdateRemovesConfigWhenNoLongerManaged(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","record":true}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"record":false}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if _, ok := fake.configs["front"]; ok {
		t.Errorf("config for front still present after the channel became unmanaged")
	}
}

func TestChannelUpdateRejectsUnknownFieldAndUnknownChannel(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	created := seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})

	unknownField := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"owner":"x"}`,
		map[string]string{"id": itoa(created.ID)}))
	unknownChannel := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"name":"X"}`,
		map[string]string{"id": "999"}))

	assertStatusContains(t, unknownField, http.StatusBadRequest, "unknown field")
	assertAnswer(t, unknownChannel, http.StatusNotFound, `{"error":"channel not found"}`)
}

func TestChannelDeleteManagedRemovesConfigAndChannel(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)

	rec := serve(s.handleChannelDelete, channelRequest(http.MethodDelete, "",
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if _, ok := fake.configs["front"]; ok {
		t.Error("managed config still present after delete")
	}
	if _, err := s.cfg.Store.ChannelByID(t.Context(), created.ID); err == nil {
		t.Error("channel still stored after delete")
	}
}

func TestChannelDeleteToleratesMissingConfig(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	created := seedChannel(t, s, store.Channel{Name: "Front", Path: "front", Source: "publisher", Managed: true})

	rec := serve(s.handleChannelDelete, channelRequest(http.MethodDelete, "",
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestChannelAuditDetailOmitsURLCredentialsAndQuery(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	createChannelViaAPI(t, s,
		`{"name":"Front","path":"front","source":"rtsp://user:secret@cam.local:554/stream?token=abc"}`)

	entries := auditEntries(t, s)

	if len(entries) != 1 || entries[0].Action != "channel.create" || entries[0].Target != "front" {
		t.Fatalf("audit = %+v, want one channel.create for front", entries)
	}
	detail := entries[0].Detail
	if !strings.Contains(detail, "cam.local:554") {
		t.Errorf("detail %s lacks the source host", detail)
	}
	for _, secret := range []string{"secret", "user", "token", "abc"} {
		if strings.Contains(detail, secret) {
			t.Errorf("detail %s leaks %q", detail, secret)
		}
	}
}

func TestReconcileChannelsAddsOnlyMissingConfigs(t *testing.T) {
	fake := &mediaFakeMTX{configs: map[string]json.RawMessage{"kept": json.RawMessage(`{}`)}}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Kept", Path: "kept", Source: "publisher", Managed: true})
	seedChannel(t, s, store.Channel{Name: "Lost", Path: "lost", Source: "publisher", Managed: true})
	seedChannel(t, s, store.Channel{Name: "Plain", Path: "plain"})

	added, err := s.ReconcileChannels(context.Background())

	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if added != 1 || !reflect.DeepEqual(fake.configCalls, []string{"add:lost"}) {
		t.Errorf("added %d with calls %v, want 1 and add:lost only", added, fake.configCalls)
	}
}

func TestChannelsListReturnsItemsEvenWhenEmpty(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})

	rec := serve(s.handleChannels, httptest.NewRequest(http.MethodGet, "/api/v1/channels", nil))

	assertAnswer(t, rec, http.StatusOK, `{"items":[]}`)
}

// itoa formats id for a path value.
func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
