package mtxapi

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// yamlPathName is the path that the YAML file defines with a source, record and runOnInit.
const yamlPathName = "cam/yaml"

// yamlConfigFor returns YAML that a user might already have: global and path-default settings
// changed from their defaults, a runOnRead hook in the path defaults, and cam/yaml with a source,
// recording and runOnInit.
func yamlConfigFor(dir string) string {
	return "readTimeout: 7s\n" +
		"runOnConnect: '/bin/true'\n" +
		"pathDefaults:\n  record: no\n  maxReaders: 5\n  runOnRead: '/bin/true'\n" +
		"paths:\n  " + yamlPathName + ":\n    source: publisher\n    record: yes\n" +
		"    recordPath: '" + filepath.Join(dir, "rec", "%path", "%Y-%m-%d_%H-%M-%S-%f") + "'\n" +
		"    runOnInit: '/bin/true'\n" +
		"  all_others:\n"
}

// startWithYAML starts MediaMTX with yamlConfigFor and returns it with the original file bytes.
func startWithYAML(t *testing.T) (*server, []byte) {
	t.Helper()
	dir := t.TempDir()
	srv := startServerWith(t, dir, newAddresses(t), yamlConfigFor(dir))
	original, err := os.ReadFile(srv.cfg)
	mustNoError(t, err)
	return srv, original
}

// TestYAMLDefinedPathsAreListedBesideAllOthers proves that paths defined in YAML and all_others
// are both listed as path configs.
func TestYAMLDefinedPathsAreListedBesideAllOthers(t *testing.T) {
	srv, _ := startWithYAML(t)

	all, err := srv.client().PathConfigs(requestContext(t))

	mustNoError(t, err)
	if !listHasName(all, yamlPathName) || !listHasName(all, "all_others") {
		t.Fatalf("path configs do not include %s and all_others", yamlPathName)
	}
}

// TestPatchOfOneFieldKeepsTheOtherYAMLFields proves that a PATCH of one field of a YAML path keeps
// every other field, and that the YAML file is not rewritten.
func TestPatchOfOneFieldKeepsTheOtherYAMLFields(t *testing.T) {
	srv, original := startWithYAML(t)
	client := srv.client()
	before := pathConfig(t, srv, yamlPathName)

	mustNoError(t, client.PatchPathConfig(requestContext(t), yamlPathName, json.RawMessage(`{"maxReaders":7}`)))

	after := pathConfig(t, srv, yamlPathName)
	if after["maxReaders"] != float64(7) {
		t.Fatalf("maxReaders = %v, want 7", after["maxReaders"])
	}
	assertSameExcept(t, before, after, "maxReaders")
	assertFileUnchanged(t, srv.cfg, original)
}

// TestAddOfYAMLPathIsRefusedAndKeepsTheConfig proves that adding a path that YAML already defines
// is refused with "path already exists", and that the YAML config is still in effect.
func TestAddOfYAMLPathIsRefusedAndKeepsTheConfig(t *testing.T) {
	srv, _ := startWithYAML(t)
	before := pathConfig(t, srv, yamlPathName)

	err := srv.client().AddPathConfig(requestContext(t), yamlPathName, json.RawMessage(`{"maxReaders":9}`))

	if apiStatus(err) != http.StatusBadRequest || apiMessage(err) != "path already exists" {
		t.Fatalf("add error = %v, want a 400 'path already exists'", err)
	}
	assertSameExcept(t, before, pathConfig(t, srv, yamlPathName))
}

// TestReplaceOfYAMLPathLosesItsYAMLFields proves what a replace does: the YAML fields that the body
// does not carry are reset, not kept, while values that come from the path defaults remain. The
// client has no replace method, so this test calls the endpoint directly.
func TestReplaceOfYAMLPathLosesItsYAMLFields(t *testing.T) {
	srv, _ := startWithYAML(t)

	postJSON(t, srv.api()+"/v3/config/paths/replace/"+yamlPathName, `{"source":"publisher"}`)

	after := pathConfig(t, srv, yamlPathName)
	if after["runOnInit"] != "" || after["record"] != false {
		t.Fatalf("after replace runOnInit=%v record=%v, want the YAML values gone", after["runOnInit"], after["record"])
	}
	if after["runOnRead"] != "/bin/true" || after["maxReaders"] != float64(5) {
		t.Fatalf("after replace runOnRead=%v maxReaders=%v, want the path-default values kept",
			after["runOnRead"], after["maxReaders"])
	}
}

// TestDeleteOfYAMLPathIsAllowedAndItReturnsAfterRestart proves that a YAML-defined path can be
// deleted through the API, that it is then gone, and that it is back after a restart because the
// YAML file was never rewritten.
func TestDeleteOfYAMLPathIsAllowedAndItReturnsAfterRestart(t *testing.T) {
	srv, original := startWithYAML(t)
	client := srv.client()

	mustNoError(t, client.DeletePathConfig(requestContext(t), yamlPathName))
	if _, err := client.PathConfig(requestContext(t), yamlPathName); !isNotFound(err) {
		t.Fatalf("deleted YAML path is still readable: %v", err)
	}

	srv.restart(t)

	if got := pathConfig(t, srv, yamlPathName)["runOnInit"]; got != "/bin/true" {
		t.Fatalf("after restart runOnInit = %v, want the YAML value back", got)
	}
	assertFileUnchanged(t, srv.cfg, original)
}

// TestGlobalPatchKeepsOtherFieldsAndRestartRestoresTheYAMLValue proves that a global PATCH keeps
// the other global fields, and that a restart returns the field to its YAML value.
func TestGlobalPatchKeepsOtherFieldsAndRestartRestoresTheYAMLValue(t *testing.T) {
	srv, _ := startWithYAML(t)
	client := srv.client()
	before := globalConfig(t, srv)

	mustNoError(t, client.PatchGlobalConfig(requestContext(t), json.RawMessage(`{"readTimeout":"11s"}`)))
	waitApplied(t, client.GlobalConfig, "readTimeout", "11s")
	assertSameExcept(t, before, globalConfig(t, srv), "readTimeout")

	srv.restart(t)
	if got := globalConfig(t, srv)["readTimeout"]; got != "7s" {
		t.Fatalf("after restart readTimeout = %v, want the YAML 7s", got)
	}
}

// TestPathDefaultsPatchKeepsOtherFieldsAndRestartRestoresTheYAMLValue proves that a PATCH of the
// path defaults keeps the other default fields, and that a restart returns the field to YAML.
func TestPathDefaultsPatchKeepsOtherFieldsAndRestartRestoresTheYAMLValue(t *testing.T) {
	srv, _ := startWithYAML(t)
	client := srv.client()
	before := pathDefaults(t, srv)

	mustNoError(t, client.PatchPathDefaults(requestContext(t), json.RawMessage(`{"maxReaders":9}`)))
	waitApplied(t, client.PathDefaults, "maxReaders", float64(9))
	assertSameExcept(t, before, pathDefaults(t, srv), "maxReaders")

	srv.restart(t)
	if got := pathDefaults(t, srv)["maxReaders"]; got != float64(5) {
		t.Fatalf("after restart maxReaders = %v, want the YAML 5", got)
	}
}

// assertFileUnchanged fails the test unless the file at path still holds original.
func assertFileUnchanged(t *testing.T, path string, original []byte) {
	t.Helper()
	now, err := os.ReadFile(path)
	mustNoError(t, err)
	if string(now) != string(original) {
		t.Fatal("the YAML file changed")
	}
}

// postJSON POSTs body to url and fails the test unless MediaMTX answers 200.
func postJSON(t *testing.T, url, body string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	mustNoError(t, err)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		t.Fatalf("POST %s = %d: %s", url, resp.StatusCode, msg)
	}
}
