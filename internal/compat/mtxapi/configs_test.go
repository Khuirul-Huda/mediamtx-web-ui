package mtxapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

// hookCommand is a command that exists on every Linux system and does nothing.
const hookCommand = "/bin/true"

// roundTripPathNames are the two kinds of path name the round trip uses: a plain name and a
// regular expression name, which cannot take runOnInit.
var roundTripPathNames = []string{"cam/round", `~^cam(\d+)$`}

// fullPathConfig starts from the running path defaults, so that every key the defaults section has
// is present, and sets the keys that matter to non-default values. The result is decoded JSON,
// so numbers compare as float64, as they do when read back. The name is the path's, not a key.
func fullPathConfig(t *testing.T, srv *server) map[string]any {
	t.Helper()
	conf := pathDefaults(t, srv)
	delete(conf, "name")
	overrides := map[string]any{
		"record":                     true,
		"recordDeleteAfter":          "2d",
		"recordSegmentDuration":      "2m0s",
		"maxReaders":                 3,
		"overridePublisher":          false,
		"useAbsoluteTimestamp":       true,
		"rtspTransport":              "tcp",
		"runOnDemand":                hookCommand,
		"runOnDemandRestart":         true,
		"runOnDemandStartTimeout":    "7s",
		"runOnDemandCloseAfter":      "9s",
		"runOnUnDemand":              hookCommand,
		"runOnAvailable":             hookCommand,
		"runOnAvailableRestart":      true,
		"runOnUnavailable":           hookCommand,
		"runOnOnline":                hookCommand,
		"runOnOnlineRestart":         true,
		"runOnOffline":               hookCommand,
		"runOnRead":                  hookCommand,
		"runOnReadRestart":           true,
		"runOnUnread":                hookCommand,
		"runOnRecordSegmentCreate":   hookCommand,
		"runOnRecordSegmentComplete": hookCommand,
	}
	for key, value := range overrides {
		conf[key] = value
	}
	return decodeObject(t, mustMarshal(t, conf))
}

// TestPathConfigRoundTripKeepsEveryKeyWithItsValue proves that a path config with every key of the
// path defaults is stored and read back as sent: the client treats configs as raw JSON, and
// MediaMTX drops nothing and changes nothing the client set. The regular expression name holds
// the same keys, without runOnInit.
func TestPathConfigRoundTripKeepsEveryKeyWithItsValue(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	conf := fullPathConfig(t, srv)
	raw := mustMarshal(t, conf)

	for _, name := range roundTripPathNames {
		t.Run(name, func(t *testing.T) {
			ctx := requestContext(t)
			mustNoError(t, client.AddPathConfig(ctx, name, raw))

			got := pathConfig(t, srv, name)
			for key, want := range conf {
				if !reflect.DeepEqual(got[key], want) {
					t.Errorf("%s = %v, want %v", key, got[key], want)
				}
			}
		})
	}
}

// TestPathConfigPatchChangesOnlyTheGivenKey proves that a PATCH of one key leaves every other key
// of the path config as it was.
func TestPathConfigPatchChangesOnlyTheGivenKey(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	const name = "cam/patched"
	mustNoError(t, client.AddPathConfig(requestContext(t), name, mustMarshal(t, fullPathConfig(t, srv))))
	before := pathConfig(t, srv, name)

	mustNoError(t, client.PatchPathConfig(requestContext(t), name, json.RawMessage(`{"maxReaders":9}`)))

	after := pathConfig(t, srv, name)
	if after["maxReaders"] != float64(9) {
		t.Fatalf("maxReaders = %v, want 9", after["maxReaders"])
	}
	assertSameExcept(t, before, after, "maxReaders")
}

// TestPathConfigDeleteRemovesOnlyThatPath proves that deleting a path config removes it from the
// list and from the get endpoint, and leaves the other configs alone.
func TestPathConfigDeleteRemovesOnlyThatPath(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	mustNoError(t, client.AddPathConfig(ctx, "cam/keep", json.RawMessage(`{"source":"publisher"}`)))
	mustNoError(t, client.AddPathConfig(ctx, "cam/drop", json.RawMessage(`{"source":"publisher"}`)))

	mustNoError(t, client.DeletePathConfig(ctx, "cam/drop"))

	if _, err := client.PathConfig(ctx, "cam/drop"); !isNotFound(err) {
		t.Fatalf("deleted config still readable: %v", err)
	}
	all, err := client.PathConfigs(ctx)
	mustNoError(t, err)
	if !listHasName(all, "cam/keep") || listHasName(all, "cam/drop") {
		t.Fatal("path config list does not show exactly the kept config")
	}
}

// mustMarshal encodes v as JSON, failing the test on error.
func mustMarshal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	mustNoError(t, err)
	return raw
}

// listHasName reports whether the raw path config list contains a config with the given name.
func listHasName(all []json.RawMessage, name string) bool {
	for _, raw := range all {
		var head struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(raw, &head) == nil && head.Name == name {
			return true
		}
	}
	return false
}
