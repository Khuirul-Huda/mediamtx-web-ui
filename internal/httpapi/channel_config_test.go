package httpapi

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// asPrincipal signs r in as a user with role.
func asPrincipal(r *http.Request, role store.Role) *http.Request {
	return r.WithContext(withPrincipal(r.Context(), auth.Principal{Name: "tester", Role: role}))
}

func TestChannelCreateRefusesPathThatMediaMTXAlreadyHas(t *testing.T) {
	original := json.RawMessage(`{"source":"rtsp://yaml.local/cam","record":true}`)
	fake := &mediaFakeMTX{configs: map[string]json.RawMessage{"front": original}}
	s := newMediaServer(t, fake)

	rec := serve(s.handleChannelCreate, channelRequest(http.MethodPost,
		`{"name":"Front","path":"front","source":"publisher"}`, nil))

	assertAnswer(t, rec, http.StatusConflict,
		`{"error":"MediaMTX already has a path named \"front\"; mtx-ui only manages paths it creates"}`)
	if len(fake.configCalls) != 0 || string(fake.configs["front"]) != string(original) {
		t.Errorf("MediaMTX changed: calls %v, config %s", fake.configCalls, fake.configs["front"])
	}
	if channels, _ := s.cfg.Store.ListChannels(t.Context()); len(channels) != 0 {
		t.Errorf("channel stored despite the refusal: %+v", channels)
	}
}

func TestChannelUpdateNameOnlySendsNoPathWrite(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)
	fake.configCalls = nil

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"name":"Renamed"}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if len(fake.configCalls) != 0 {
		t.Errorf("config calls = %v, want none", fake.configCalls)
	}
}

func TestChannelUpdateRecordSendsOnlyRecord(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)
	fake.configPatchBodies = nil

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"record":true}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if want := []string{`{"record":true}`}; !reflect.DeepEqual(fake.configPatchBodies, want) {
		t.Errorf("PATCH bodies = %v, want %v", fake.configPatchBodies, want)
	}
}

func TestChannelUpdateMovesManagedPathAddingNewBeforeDeletingOld(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)
	fake.configCalls = nil

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"path":"front2"}`,
		map[string]string{"id": itoa(created.ID)}))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if want := []string{"add:front2", "delete:front"}; !reflect.DeepEqual(fake.configCalls, want) {
		t.Errorf("config calls = %v, want %v", fake.configCalls, want)
	}
}

func TestChannelUpdateToPathMediaMTXAlreadyHasIsRefusedAndKeepsOldChannel(t *testing.T) {
	fake := &mediaFakeMTX{configs: map[string]json.RawMessage{"taken": json.RawMessage(`{"source":"publisher"}`)}}
	s := newMediaServer(t, fake)
	created := createChannelViaAPI(t, s, `{"name":"Front","path":"front","source":"publisher"}`)

	rec := serve(s.handleChannelUpdate, channelRequest(http.MethodPatch, `{"path":"taken"}`,
		map[string]string{"id": itoa(created.ID)}))

	assertStatusContains(t, rec, http.StatusConflict, `MediaMTX already has a path named \"taken\"`)
	stored, _ := s.cfg.Store.ChannelByID(t.Context(), created.ID)
	if stored.Path != "front" {
		t.Errorf("stored path = %q, want front after the refusal", stored.Path)
	}
	if _, ok := fake.configs["front"]; !ok {
		t.Errorf("old path config was deleted after the refusal")
	}
}

func TestChangedKeysReturnsOnlyKeysWhoseValueDiffers(t *testing.T) {
	live := map[string]json.RawMessage{"source": json.RawMessage(`"publisher"`), "record": json.RawMessage(`false`)}
	desired := map[string]json.RawMessage{
		"source": json.RawMessage(`"publisher"`),
		"record": json.RawMessage(`true`),
		"extra":  json.RawMessage(`"x"`),
	}

	got := changedKeys(live, desired)

	want := map[string]json.RawMessage{"record": json.RawMessage(`true`), "extra": json.RawMessage(`"x"`)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changedKeys = %s, want %s", mustJSON(t, got), mustJSON(t, want))
	}
}

func TestAdminSetsRunOnInitAndAuditOmitsTheCommand(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"runOnInit":"","record":false}`)}
	s := newMediaServer(t, fake)
	body := `{"name":"Front","path":"front","source":"publisher","extra":{"runOnInit":"ffmpeg -i rtsp://u:pw@x"}}`

	rec := serve(s.handleChannelCreate, asPrincipal(channelRequest(http.MethodPost, body, nil), store.RoleAdmin))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(string(fake.configs["front"]), `"runOnInit":"ffmpeg -i rtsp://u:pw@x"`) {
		t.Errorf("MediaMTX config = %s, want runOnInit sent", fake.configs["front"])
	}
	extra := auditEntryNamed(t, s, "channel.extra")
	if extra.Detail != `["runOnInit"]` {
		t.Fatalf("extra audit detail = %s, want only the key name", extra.Detail)
	}
	for _, entry := range auditEntries(t, s) {
		if strings.Contains(entry.Detail, "ffmpeg") || strings.Contains(entry.Detail, "pw") {
			t.Errorf("audit entry %s holds the command", entry.Detail)
		}
	}
}

func TestOperatorCannotSetServerSideSettings(t *testing.T) {
	for _, extra := range []string{`{"runOnInit":"id"}`, `{"recordPath":"/etc/x"}`} {
		t.Run(extra, func(t *testing.T) {
			fake := &mediaFakeMTX{defaults: json.RawMessage(`{"runOnInit":"","recordPath":""}`)}
			s := newMediaServer(t, fake)

			rec := serve(s.handleChannelCreate, asPrincipal(channelRequest(http.MethodPost,
				`{"name":"Front","path":"front","source":"publisher","extra":`+extra+`}`, nil), store.RoleOperator))

			assertStatusContains(t, rec, http.StatusForbidden, "admin")
			if len(fake.configCalls) != 0 {
				t.Errorf("config calls = %v, want none", fake.configCalls)
			}
		})
	}
}

func TestExtraSettingsAreValidatedAgainstPathDefaults(t *testing.T) {
	tests := []struct {
		name     string
		defaults string
		body     string
		status   int
		wantText string
	}{
		{name: "unknown key", defaults: `{"record":false}`,
			body:   `{"name":"a","path":"a","source":"publisher","extra":{"nope":1}}`,
			status: http.StatusBadRequest, wantText: `unknown MediaMTX path setting \"nope\"`},
		{name: "source is a channel field", defaults: `{"maxReaders":0}`,
			body:   `{"name":"a","path":"a","source":"publisher","extra":{"source":"x"}}`,
			status: http.StatusBadRequest, wantText: `unknown MediaMTX path setting \"source\"`},
		{name: "wrong type", defaults: `{"maxReaders":0}`,
			body:   `{"name":"a","path":"a","source":"publisher","extra":{"maxReaders":"many"}}`,
			status: http.StatusBadRequest, wantText: `\"maxReaders\" must be a number`},
		{name: "unmanaged channel", defaults: `{"maxReaders":0}`,
			body:   `{"name":"a","path":"a","extra":{"maxReaders":2}}`,
			status: http.StatusBadRequest, wantText: "managed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &mediaFakeMTX{defaults: json.RawMessage(tt.defaults)}
			s := newMediaServer(t, fake)

			rec := serve(s.handleChannelCreate, asPrincipal(channelRequest(http.MethodPost, tt.body, nil), store.RoleAdmin))

			assertStatusContains(t, rec, tt.status, tt.wantText)
			if len(fake.configCalls) != 0 {
				t.Errorf("invalid extras reached MediaMTX: %v", fake.configCalls)
			}
		})
	}
}

func TestChannelUpdateWithEmptyExtraRestoresPathDefaultValue(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"runOnInit":""}`)}
	s := newMediaServer(t, fake)
	created := createAdminChannel(t, s, `{"name":"Front","path":"front","source":"publisher","extra":{"runOnInit":"id"}}`)

	rec := serve(s.handleChannelUpdate, asPrincipal(channelRequest(http.MethodPatch, `{"extra":{}}`,
		map[string]string{"id": itoa(created.ID)}), store.RoleAdmin))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(string(fake.configs["front"]), `"runOnInit":""`) {
		t.Errorf("MediaMTX config = %s, want runOnInit back at its default", fake.configs["front"])
	}
	left, _ := s.cfg.Store.OverlayEntries(t.Context(), store.OverlayPath, "front")
	if len(left) != 0 {
		t.Errorf("overlay still holds %d extra settings", len(left))
	}
}

// createAdminChannel creates a managed channel as an administrator and returns its view.
func createAdminChannel(t *testing.T, s *Server, body string) channelView {
	t.Helper()
	rec := serve(s.handleChannelCreate, asPrincipal(channelRequest(http.MethodPost, body, nil), store.RoleAdmin))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var got channelView
	decodeBody(t, rec, &got)
	return got
}

// auditEntryNamed returns the single audit entry with action, failing the test when there is not exactly one.
func auditEntryNamed(t *testing.T, s *Server, action string) store.AuditEntry {
	t.Helper()
	var found []store.AuditEntry
	for _, entry := range auditEntries(t, s) {
		if entry.Action == action {
			found = append(found, entry)
		}
	}
	if len(found) != 1 {
		t.Fatalf("audit entries for %s = %d, want 1", action, len(found))
	}
	return found[0]
}

// mustJSON renders v for a failure message.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}
