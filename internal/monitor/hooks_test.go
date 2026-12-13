package monitor

import (
	"reflect"
	"strings"
	"testing"
)

func TestChannelHooksSetTheEightChannelKeysToTheirCommands(t *testing.T) {
	hooks := ChannelHooks(setupWith(ModeBasic), "cam")

	want := []string{"runOnAvailable", "runOnUnavailable", "runOnOnline", "runOnOffline",
		"runOnRead", "runOnUnread", "runOnRecordSegmentCreate", "runOnRecordSegmentComplete"}
	if got := sortedKeysOf(hooks); !reflect.DeepEqual(got, sortedCopy(want)) {
		t.Fatalf("keys = %v, want %v", got, sortedCopy(want))
	}
	if hooks["runOnRead"] != Command(setupWith(ModeBasic), KindRead, "cam") {
		t.Errorf("runOnRead = %q, want the read command", hooks["runOnRead"])
	}
}

func TestConnectionHooksSetTheGlobalConnectKeys(t *testing.T) {
	hooks := ConnectionHooks(setupWith(ModeExtended))

	if got := sortedKeysOf(hooks); !reflect.DeepEqual(got, []string{"runOnConnect", "runOnDisconnect"}) {
		t.Fatalf("keys = %v, want runOnConnect and runOnDisconnect", got)
	}
	if !strings.Contains(hooks["runOnDisconnect"], "/api/v1/mtx/hook/disconnect?path=") {
		t.Errorf("runOnDisconnect = %q, want the disconnect URL", hooks["runOnDisconnect"])
	}
}

func TestIsChannelHookKeyMatchesOnlyMonitoringKeys(t *testing.T) {
	if !IsChannelHookKey("runOnRead") || !IsChannelHookKey("runOnRecordSegmentComplete") {
		t.Error("a monitoring key was not recognised")
	}
	if IsChannelHookKey("runOnInit") || IsChannelHookKey("runOnConnect") {
		t.Error("a key monitoring does not use was recognised")
	}
}

func TestEveryKindHasAKnownKeyOrIsTheProbe(t *testing.T) {
	for _, kind := range AllKinds() {
		if kind == KindProbe {
			continue
		}
		if KeyOf(kind) == "" {
			t.Errorf("kind %s has no MediaMTX key", kind)
		}
	}
	if KeyOf(KindProbe) != "runOnInit" {
		t.Errorf("probe key = %q, want runOnInit", KeyOf(KindProbe))
	}
}

func TestKindNamesAreTheURLSegments(t *testing.T) {
	if KindSegmentCreate != "segment_create" || KindConnect != "connect" {
		t.Errorf("kind names changed: %q, %q", KindSegmentCreate, KindConnect)
	}
}

func TestIsKnownKindRejectsAnUnknownName(t *testing.T) {
	if !IsKnownKind("online") || IsKnownKind("publish") || IsKnownKind("") {
		t.Error("IsKnownKind did not separate known from unknown names")
	}
}

func sortedKeysOf(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return sortedCopy(keys)
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}
