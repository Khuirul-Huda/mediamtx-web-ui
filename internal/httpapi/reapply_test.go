package httpapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// restartMediaMTX resets the fake's global config to the values mediamtx.yml holds, as a restart does.
func restartMediaMTX(fake *mediaFakeMTX, yaml string) {
	fake.global = json.RawMessage(yaml)
}

const yamlGlobal = `{"logLevel":"info","readTimeout":"10s","writeTimeout":"10s"}`

func TestReapplyAfterRestartSendsOverlayKeysInOneGlobalPatch(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(yamlGlobal)}
	s := newMediaServer(t, fake)
	serve(s.handleGlobalConfigPatch, patchRequest(`{"logLevel":"warn","writeTimeout":"5s"}`))
	restartMediaMTX(fake, yamlGlobal)
	patchesBefore := len(fake.globalPatches)

	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("ReapplyConfig: %v", err)
	}
	if report.GlobalKeys != 2 {
		t.Errorf("GlobalKeys = %d, want 2", report.GlobalKeys)
	}
	if got := len(fake.globalPatches) - patchesBefore; got != 1 {
		t.Fatalf("global PATCHes = %d, want exactly 1", got)
	}
	want := json.RawMessage(`{"logLevel":"warn","writeTimeout":"5s"}`)
	if last := fake.globalPatches[len(fake.globalPatches)-1]; !reflect.DeepEqual(last, want) {
		t.Errorf("patch = %s, want %s", last, want)
	}
}

func TestReapplyWithNothingChangedSendsNoWrite(t *testing.T) {
	fake := &mediaFakeMTX{global: json.RawMessage(yamlGlobal)}
	s := newMediaServer(t, fake)
	serve(s.handleGlobalConfigPatch, patchRequest(`{"logLevel":"warn"}`))

	if _, err := s.ReapplyConfig(t.Context()); err != nil {
		t.Fatalf("first ReapplyConfig: %v", err)
	}
	patches := len(fake.globalPatches)
	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("second ReapplyConfig: %v", err)
	}
	if report != (ReapplyReport{}) {
		t.Errorf("second report = %+v, want no changes", report)
	}
	if len(fake.globalPatches) != patches {
		t.Errorf("second run sent a global PATCH")
	}
}

func TestReapplyAddsMissingManagedPathWithItsExtras(t *testing.T) {
	fake := &mediaFakeMTX{defaults: json.RawMessage(`{"runOnInit":""}`)}
	s := newMediaServer(t, fake)
	createAdminChannel(t, s, `{"name":"Front","path":"front","source":"publisher","extra":{"runOnInit":"id"}}`)
	restartMediaMTX(fake, yamlGlobal)
	delete(fake.configs, "front")
	fake.configCalls = nil

	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("ReapplyConfig: %v", err)
	}
	if report.PathsAdded != 1 || !reflect.DeepEqual(fake.configCalls, []string{"add:front"}) {
		t.Errorf("report %+v, calls %v; want one path added", report, fake.configCalls)
	}
	if !strings.Contains(string(fake.configs["front"]), `"runOnInit":"id"`) {
		t.Errorf("re-added config = %s, want its runOnInit", fake.configs["front"])
	}
}

func TestReapplyPatchesOnlyTheDifferingPathKeys(t *testing.T) {
	fake := &mediaFakeMTX{configs: map[string]json.RawMessage{"front": json.RawMessage(`{"source":"publisher","record":false}`)}}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Front", Path: "front", Source: "publisher", Record: true, Managed: true})
	fake.configPatchBodies = nil

	report, err := s.ReapplyConfig(t.Context())

	if err != nil {
		t.Fatalf("ReapplyConfig: %v", err)
	}
	if report.PathsPatched != 1 {
		t.Errorf("PathsPatched = %d, want 1", report.PathsPatched)
	}
	if want := []string{`{"record":true}`}; !reflect.DeepEqual(fake.configPatchBodies, want) {
		t.Errorf("PATCH bodies = %v, want %v", fake.configPatchBodies, want)
	}
}

func TestReapplyLeavesUnmanagedChannelsAlone(t *testing.T) {
	fake := &mediaFakeMTX{}
	s := newMediaServer(t, fake)
	seedChannel(t, s, store.Channel{Name: "Hall", Path: "hall"})

	report, err := s.ReapplyConfig(t.Context())

	if err != nil || report != (ReapplyReport{}) || len(fake.configCalls) != 0 {
		t.Errorf("report %+v, err %v, calls %v; want nothing touched", report, err, fake.configCalls)
	}
}
