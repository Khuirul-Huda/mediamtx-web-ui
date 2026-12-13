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

func TestGlobalConfigGetMasksNestedSecretKeys(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(`{"srtPublishPassphrase":"sekrit-1","logLevel":"info"}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handleGlobalConfig, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/global", nil))

	assertAnswer(t, rec, http.StatusOK, `{"logLevel":"info","srtPublishPassphrase":"********"}`)
}

func TestPathDefaultsGetMasksSecretKeys(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"publishPass":"sekrit-2","readUser":"viewer"}`)}
	s := newMediaServer(t, fake)

	rec := serve(s.handlePathDefaults, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/path-defaults", nil))

	assertAnswer(t, rec, http.StatusOK, `{"publishPass":"********","readUser":"viewer"}`)
}

func TestPathConfigsGetMasksSecretKeysInEveryItem(t *testing.T) {
	fake := &mediaFakeMTX{configList: []json.RawMessage{
		json.RawMessage(`{"name":"cam1","readPass":"sekrit-3"}`),
		json.RawMessage(`{"name":"cam2","source":{"nested":{"srtReadPassphrase":"sekrit-4"}}}`),
	}}
	s := newMediaServer(t, fake)

	rec := serve(s.handlePathConfigs, httptest.NewRequest(http.MethodGet, "/api/v1/server/config/paths", nil))

	assertAnswer(t, rec, http.StatusOK,
		`{"items":[{"name":"cam1","readPass":"********"},`+
			`{"name":"cam2","source":{"nested":{"srtReadPassphrase":"********"}}}]}`)
	if strings.Contains(rec.Body.String(), "sekrit") {
		t.Fatalf("secret leaked: %s", rec.Body.String())
	}
}

func TestRedactSecretsMasksOnlyNonEmptySecretStrings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "top-level secret string",
			in:   `{"publishPass":"x"}`,
			want: `{"publishPass":"********"}`,
		},
		{
			name: "empty secret string stays empty",
			in:   `{"readPass":""}`,
			want: `{"readPass":""}`,
		},
		{
			name: "secret key with a non-string value is walked, not masked",
			in:   `{"pass":{"pass":"inner"}}`,
			want: `{"pass":{"pass":"********"}}`,
		},
		{
			name: "suffix match is case-insensitive and covers passphrase",
			in:   `{"srtReadPassphrase":"a","PASS":"b","Passphrase":"c"}`,
			want: `{"PASS":"********","Passphrase":"********","srtReadPassphrase":"********"}`,
		},
		{
			name: "nested objects inside arrays inside objects",
			in:   `{"a":[{"b":{"readPass":"r"},"keep":"k"},[{"srtPublishPassphrase":"p"}]]}`,
			want: `{"a":[{"b":{"readPass":"********"},"keep":"k"},[{"srtPublishPassphrase":"********"}]]}`,
		},
		{
			name: "authInternalUsers entries are masked per user",
			in:   `{"authInternalUsers":[{"user":"any","pass":""},{"user":"admin","pass":"hunter2","permissions":[{"action":"api"}]}]}`,
			want: `{"authInternalUsers":[{"pass":"","user":"any"},{"pass":"********","permissions":[{"action":"api"}],"user":"admin"}]}`,
		},
		{
			name: "non-secret keys and numbers pass through unchanged",
			in:   `{"logLevel":"info","readTimeout":10,"ratio":1.5,"enabled":true,"nothing":null}`,
			want: `{"enabled":true,"logLevel":"info","nothing":null,"ratio":1.5,"readTimeout":10}`,
		},
		{
			name: "a key that only contains pass but does not end in it stays visible",
			in:   `{"passthrough":"ok","passage":"visible"}`,
			want: `{"passage":"visible","passthrough":"ok"}`,
		},
		{
			name: "password key is masked",
			in:   `{"password":"p1"}`,
			want: `{"password":"********"}`,
		},
		{
			name: "secret suffix is masked, as in hlsCDNSecret",
			in:   `{"hlsCDNSecret":"s1","clientSecret":"s2"}`,
			want: `{"clientSecret":"********","hlsCDNSecret":"********"}`,
		},
		{
			name: "token suffix is masked, as in whepBearerToken and whipBearerToken",
			in:   `{"whepBearerToken":"t1","whipBearerToken":"t2","token":"t3"}`,
			want: `{"token":"********","whepBearerToken":"********","whipBearerToken":"********"}`,
		},
		{
			name: "serverKey is a file path and stays visible",
			in:   `{"serverKey":"/etc/mtx/server.key","serverCert":"/etc/mtx/server.crt"}`,
			want: `{"serverCert":"/etc/mtx/server.crt","serverKey":"/etc/mtx/server.key"}`,
		},
		{
			name: "URL password is masked and the rest of the URL is kept",
			in:   `{"source":"rtsp://user:hunter2@cam.local:554/stream?x=1"}`,
			want: `{"source":"rtsp://user:********@cam.local:554/stream?x=1"}`,
		},
		{
			name: "URL without a password is unchanged",
			in:   `{"source":"rtsp://user@cam.local/stream"}`,
			want: `{"source":"rtsp://user@cam.local/stream"}`,
		},
		{
			name: "plain text with an at sign is unchanged",
			in:   `{"note":"mail me at a@b"}`,
			want: `{"note":"mail me at a@b"}`,
		},
		{
			name: "URL passwords inside arrays are masked",
			in:   `{"sources":["srt://u:p1@h1:9000","https://h2/x"]}`,
			want: `{"sources":["srt://u:********@h1:9000","https://h2/x"]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := redactSecrets(json.RawMessage(tt.in))
			if err != nil {
				t.Fatalf("redactSecrets: %v", err)
			}

			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("encoding result: %v", err)
			}
			if string(encoded) != tt.want {
				t.Fatalf("got %s, want %s", encoded, tt.want)
			}
		})
	}
}

func TestRedactSecretsRejectsInvalidJSON(t *testing.T) {
	_, err := redactSecrets(json.RawMessage(`{"a":`))

	if err == nil {
		t.Fatal("invalid JSON accepted")
	}
}

func TestChannelViewsMaskSourcePasswordButStoreKeepsIt(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s,
		`{"name":"Front","path":"front","source":"rtsp://user:hunter2@cam.local/stream"}`)

	if created.Source != "rtsp://user:********@cam.local/stream" {
		t.Errorf("create answer source = %q, want password masked", created.Source)
	}
	stored, err := s.cfg.Store.ChannelByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("reading channel: %v", err)
	}
	if stored.Source != "rtsp://user:hunter2@cam.local/stream" {
		t.Errorf("stored source = %q, want the password kept", stored.Source)
	}
	if conf := string(fake.configs["front"]); !strings.Contains(conf, "hunter2") {
		t.Errorf("MediaMTX config %s lost the source password", conf)
	}
}

func TestChannelListAndPathViewsMaskSourcePassword(t *testing.T) {
	fake := &mediaFakeMTX{paths: []mtx.Path{{Name: "front", Online: true}}}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Front", Path: "front", Source: "srt://u:hunter2@h:9000"})

	list := serve(s.handleChannels, httptest.NewRequest(http.MethodGet, "/api/v1/channels", nil))
	paths := serve(s.handlePaths, httptest.NewRequest(http.MethodGet, "/api/v1/paths", nil))
	one := serve(s.handlePath, withPathValues(httptest.NewRequest(http.MethodGet, "/api/v1/paths/front", nil),
		map[string]string{"name": "front"}))

	for name, rec := range map[string]*httptest.ResponseRecorder{"list": list, "paths": paths, "path": one} {
		if strings.Contains(rec.Body.String(), "hunter2") {
			t.Errorf("%s view leaks the source password: %s", name, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "srt://u:********@h:9000") {
			t.Errorf("%s view lacks the masked source: %s", name, rec.Body.String())
		}
	}
}

func TestChannelUpdateWithoutSourceKeepsStoredPassword(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s,
		`{"name":"Front","path":"front","source":"rtsp://user:hunter2@cam.local/stream"}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"name":"Renamed"}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	stored, err := s.cfg.Store.ChannelByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("reading channel: %v", err)
	}
	if stored.Source != "rtsp://user:hunter2@cam.local/stream" {
		t.Errorf("stored source = %q, want the original kept", stored.Source)
	}
	if conf := string(fake.configs["front"]); !strings.Contains(conf, "hunter2") {
		t.Errorf("MediaMTX config lost the source password: %s", conf)
	}
}

func TestChannelUpdateWithMaskedSourceEchoKeepsRealCredential(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s,
		`{"name":"Front","path":"front","source":"rtsp://user:hunter2@cam.local/stream"}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch,
		`{"name":"Renamed","source":"rtsp://user:********@cam.local/stream"}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	stored, err := s.cfg.Store.ChannelByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("reading channel: %v", err)
	}
	if stored.Name != "Renamed" || stored.Source != "rtsp://user:hunter2@cam.local/stream" {
		t.Errorf("stored = name %q source %q, want the rename and the real source", stored.Name, stored.Source)
	}
	if conf := string(fake.configs["front"]); !strings.Contains(conf, "hunter2") || strings.Contains(conf, "********") {
		t.Errorf("MediaMTX config = %s, want the real credential", conf)
	}
}

func TestChannelUpdateWithNewSourceReplacesStoredSource(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s,
		`{"name":"Front","path":"front","source":"rtsp://user:hunter2@cam.local/stream"}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch,
		`{"source":"rtsp://other.local/stream"}`, map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	stored, err := s.cfg.Store.ChannelByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("reading channel: %v", err)
	}
	if stored.Source != "rtsp://other.local/stream" {
		t.Errorf("stored source = %q, want the new source", stored.Source)
	}
}
