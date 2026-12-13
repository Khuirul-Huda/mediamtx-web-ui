package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// patchRequest builds a PATCH with a JSON body for an overlay handler.
func patchRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/global", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

// restoreRequest builds a DELETE for one key of a config scope.
func restoreRequest(key string) *http.Request {
	return withPathValues(httptest.NewRequest(http.MethodDelete, "/api/v1/server/config/global/"+key, nil),
		map[string]string{"key": key})
}

func TestGlobalPatchRecordsOverlayWithTheLiveValueAsBase(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(`{"logLevel":"info","readTimeout":"10s"}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handleGlobalConfigPatch, patchRequest(`{"logLevel":"warn"}`))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	entry, err := s.cfg.Store.OverlayEntry(t.Context(), store.OverlayGlobal, "", "logLevel")
	if err != nil {
		t.Fatalf("overlay entry: %v", err)
	}
	if string(entry.Value) != `"warn"` || string(entry.Base) != `"info"` {
		t.Errorf("overlay = value %s base %s, want \"warn\" over \"info\"", entry.Value, entry.Base)
	}
}

func TestGlobalPatchDropsMaskedEchoAndSendsTheRest(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(`{"logLevel":"info","readTimeout":"10s"}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handleGlobalConfigPatch, patchRequest(`{"logLevel":"********","readTimeout":"5s"}`))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if want := []json.RawMessage{json.RawMessage(`{"readTimeout":"5s"}`)}; !reflect.DeepEqual(fake.globalPatches, want) {
		t.Errorf("patches = %s, want %s", mustJSON(t, fake.globalPatches), mustJSON(t, want))
	}
	if _, err := s.cfg.Store.OverlayEntry(t.Context(), store.OverlayGlobal, "", "logLevel"); err == nil {
		t.Errorf("masked echo was stored in the overlay")
	}
}

func TestRestoreGlobalKeyPatchesBaseAndDeletesTheRow(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(`{"logLevel":"info"}`)}
	s := newMediaServer(t, fake)
	serve(s.handleGlobalConfigPatch, patchRequest(`{"logLevel":"warn"}`))

	rec := serve(s.handleGlobalConfigRestore, restoreRequest("logLevel"))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if want := `{"logLevel":"info"}`; string(fake.global) != want {
		t.Errorf("global = %s, want the base %s", fake.global, want)
	}
	if _, err := s.cfg.Store.OverlayEntry(t.Context(), store.OverlayGlobal, "", "logLevel"); err == nil {
		t.Errorf("overlay row still present after restore")
	}
}

func TestRestoreKeyNotInOverlayReturns404(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})

	rec := serve(s.handleGlobalConfigRestore, restoreRequest("logLevel"))

	assertStatusContains(t, rec, http.StatusNotFound, "mtx-ui")
}

func TestPathDefaultsPatchAppearsInOverlayListWithoutSecrets(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"record":false}`)}
	s := newMediaServer(t, fake)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/path-defaults", strings.NewReader(`{"record":true}`))
	serve(s.handlePathDefaultsPatch, req)

	rec := serve(s.handleOverlay, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/overlay", nil))

	assertAnswer(t, rec, http.StatusOK,
		`{"items":[{"scope":"pathdefaults","name":"","key":"record","value":true,"base":false}]}`)
}

func TestOverlayListMasksSecretValues(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{})
	if err := s.cfg.Store.PutOverlay(t.Context(), store.OverlayEntry{Scope: store.OverlayGlobal,
		Key: "rtspAuthPass", Value: []byte(`"hunter2"`), Base: []byte(`""`)}); err != nil {
		t.Fatalf("seeding overlay: %v", err)
	}

	rec := serve(s.handleOverlay, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/overlay", nil))

	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatalf("overlay answer leaks a secret: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"value":"********"`) {
		t.Errorf("answer %s lacks the masked secret", rec.Body.String())
	}
}

func TestChannelDeleteClearsItsExtraSettings(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"maxReaders":0}`)}
	s := newMediaServer(t, fake)
	created := createAdminChannel(t, s, `{"name":"Front","path":"front","source":"publisher","extra":{"maxReaders":2}}`)

	rec := serve(s.handleChannelDelete, asPrincipal(channelRequest(http.MethodDelete, "",
		map[string]string{"id": itoa(created.ID)}), store.RoleAdmin))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	left, _ := s.cfg.Store.OverlayEntries(t.Context(), store.OverlayPath, "front")
	if len(left) != 0 {
		t.Errorf("overlay still holds %d extra settings after delete", len(left))
	}
}

func TestChannelPathMoveCarriesItsExtraSettings(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"maxReaders":0}`)}
	s := newMediaServer(t, fake)
	created := createAdminChannel(t, s, `{"name":"Front","path":"front","source":"publisher","extra":{"maxReaders":2}}`)

	rec := serve(s.handleChannelUpdate, asPrincipal(channelRequest(http.MethodPatch, `{"path":"back","extra":{"maxReaders":3}}`,
		map[string]string{"id": itoa(created.ID)}), store.RoleAdmin))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(string(fake.configs["back"]), `"maxReaders":3`) {
		t.Errorf("MediaMTX config of back = %s, want maxReaders 3", fake.configs["back"])
	}
	old, _ := s.cfg.Store.OverlayEntries(t.Context(), store.OverlayPath, "front")
	moved, _ := s.cfg.Store.OverlayEntries(t.Context(), store.OverlayPath, "back")
	if len(old) != 0 || len(moved) != 1 || string(moved[0].Value) != "3" {
		t.Errorf("overlay front = %v, back = %v; want front empty and back maxReaders 3", old, moved)
	}
}
