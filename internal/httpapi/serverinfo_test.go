package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

const sampleMetrics = `# HELP paths_inbound_bytes received
paths_inbound_bytes{name="a"} 100
paths_inbound_bytes{name="b"} 50
paths_outbound_bytes{name="a"} 30
paths_readers{name="a"} 2
paths{name="a"} 1
paths{name="b"} 1
`

func TestServerInfoSummarisesMetrics(t *testing.T) {
	started := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fake := &mediaFakeMTX{
		info:    mtx.Info{Version: "v1.22.1", Started: started},
		metrics: []byte(sampleMetrics),
	}
	s := newMediaServer(t, fake)
	s.cfg.Version = "1.1.0"

	rec := serve(s.handleServerInfo, httptest.NewRequest(http.MethodGet, "/api/v1/server/info", nil))

	assertAnswer(t, rec, http.StatusOK,
		`{"mediamtx":{"version":"v1.22.1","started":"2026-01-01T00:00:00Z"},`+
			`"mtxui":{"version":"1.1.0"},`+
			`"metrics":{"available":true,"inboundBytes":150,"outboundBytes":30,"paths":2,"readers":2}}`)
}

func TestServerInfoStill200WhenMetricsAreUnavailable(t *testing.T) {
	fake := &mediaFakeMTX{info: mtx.Info{Version: "v1.22.1"}, metricsErr: errBoom}
	s := newMediaServer(t, fake)

	rec := serve(s.handleServerInfo, httptest.NewRequest(http.MethodGet, "/api/v1/server/info", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"metrics":{"available":false}`) {
		t.Errorf("body %s lacks unavailable metrics", rec.Body.String())
	}
}

func TestServerInfoAnswers502WhenMediaMTXFails(t *testing.T) {
	s := newMediaServer(t, &mediaFakeMTX{infoErr: errBoom})

	rec := serve(s.handleServerInfo, httptest.NewRequest(http.MethodGet, "/api/v1/server/info", nil))

	assertAnswer(t, rec, http.StatusBadGateway, `{"error":"MediaMTX is not reachable"}`)
}

func TestGlobalConfigGetRedactsInternalUserPasswords(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(`{"logLevel":"info","authInternalUsers":[` +
		`{"user":"any","pass":""},{"user":"admin","pass":"hunter2"}]}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handleGlobalConfig, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/global", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatalf("password leaked: %s", rec.Body.String())
	}
	var got struct {
		LogLevel          string           `json:"logLevel"`
		AuthInternalUsers []map[string]any `json:"authInternalUsers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding answer: %v", err)
	}
	if got.LogLevel != "info" || got.AuthInternalUsers[1]["pass"] != "********" || got.AuthInternalUsers[1]["user"] != "admin" {
		t.Errorf("got %+v, want logLevel kept and pass masked", got)
	}
}

func TestConfigPatchRefusesKeysOnlyMediaMTXYAMLMayChange(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantText string
	}{
		{name: "authMethod", body: `{"authMethod":"http"}`, wantText: "authMethod can only be changed in mediamtx.yml"},
		{name: "apiAddress", body: `{"apiAddress":":9997"}`, wantText: "apiAddress can only be changed in mediamtx.yml"},
		{name: "paths", body: `{"paths":{}}`, wantText: "paths can only be changed in mediamtx.yml"},
		{name: "pathDefaults", body: `{"pathDefaults":{}}`, wantText: "pathDefaults can only be changed in mediamtx.yml"},
		{name: "not an object", body: `["logLevel"]`, wantText: "JSON object"},
		{name: "null body", body: `null`, wantText: "JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &mediaFakeMTX{}
			s := newMediaServer(t, fake)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/global", strings.NewReader(tt.body))

			rec := serve(s.handleGlobalConfigPatch, req)

			assertStatusContains(t, rec, http.StatusBadRequest, tt.wantText)
			if len(fake.globalPatches) != 0 {
				t.Errorf("refused patch reached MediaMTX")
			}
		})
	}
}

func TestGlobalConfigPatchForwardsAllowedKeysAndAuditsNamesOnly(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/global",
		strings.NewReader(`{"readTimeout":"10s","logLevel":"debug"}`))

	rec := serve(s.handleGlobalConfigPatch, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if len(fake.globalPatches) != 1 {
		t.Fatalf("patches sent = %d, want 1", len(fake.globalPatches))
	}
	entries := auditEntries(t, s)
	if len(entries) != 1 || entries[0].Action != "config.global" || entries[0].Detail != `["logLevel","readTimeout"]` {
		t.Errorf("audit = %+v, want config.global with sorted key names", entries)
	}
}

func TestPathDefaultsPatchRefusesAPIKeysAndAuditsNamesOnly(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)

	refused := serve(s.handlePathDefaultsPatch,
		httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/path-defaults", strings.NewReader(`{"apiUser":"x"}`)))
	accepted := serve(s.handlePathDefaultsPatch,
		httptest.NewRequest(http.MethodPatch, "/api/v1/server/config/path-defaults",
			strings.NewReader(`{"record":true,"recordPath":"/rec"}`)))

	assertStatusContains(t, refused, http.StatusBadRequest, "apiUser can only be changed in mediamtx.yml")
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("accepted status = %d, want 204", accepted.Code)
	}
	entries := auditEntries(t, s)
	if len(entries) != 1 || entries[0].Action != "config.pathdefaults" || entries[0].Detail != `["record","recordPath"]` {
		t.Errorf("audit = %+v, want config.pathdefaults with key names only", entries)
	}
	if strings.Contains(entries[0].Detail, "/rec") {
		t.Errorf("audit detail carries a value: %s", entries[0].Detail)
	}
}

func TestPathDefaultsGetReturnsMediaMTXAnswer(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"record":false}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handlePathDefaults, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/path-defaults", nil))

	assertAnswer(t, rec, http.StatusOK, `{"record":false}`)
}

func TestPathConfigsListReturnsItemsEvenWhenEmpty(t *testing.T) {
	tests := []struct {
		name string
		list []json.RawMessage
		want string
	}{
		{name: "none", list: nil, want: `{"items":[]}`},
		{name: "one", list: []json.RawMessage{json.RawMessage(`{"name":"cam1"}`)}, want: `{"items":[{"name":"cam1"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newMediaServer(t, &mediaFakeMTX{configList: tt.list})

			rec := serve(s.handlePathConfigs, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/paths", nil))

			assertAnswer(t, rec, http.StatusOK, tt.want)
		})
	}
}
