package mtxapi

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// decodeObject decodes a raw JSON object into a map, failing the test when it is not an object.
func decodeObject(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decoding %.200s: %v", raw, err)
	}
	return fields
}

// globalConfig returns the running global configuration as a map.
func globalConfig(t *testing.T, srv *server) map[string]any {
	t.Helper()
	raw, err := srv.client().GlobalConfig(requestContext(t))
	mustNoError(t, err)
	return decodeObject(t, raw)
}

// pathDefaults returns the running path defaults as a map.
func pathDefaults(t *testing.T, srv *server) map[string]any {
	t.Helper()
	raw, err := srv.client().PathDefaults(requestContext(t))
	mustNoError(t, err)
	return decodeObject(t, raw)
}

// waitApplied waits until the running configuration that get reads shows want under key. MediaMTX
// answers a config PATCH before it has applied it, so an immediate read can return the old value.
func waitApplied(t *testing.T, get func(context.Context) (json.RawMessage, error), key string, want any) {
	t.Helper()
	waitFor(t, readyTimeout, func() bool {
		raw, err := get(requestContext(t))
		var fields map[string]any
		return err == nil && json.Unmarshal(raw, &fields) == nil && fields[key] == want
	}, "MediaMTX did not apply "+key)
}

// pathConfig returns the running configuration of one path as a map.
func pathConfig(t *testing.T, srv *server, name string) map[string]any {
	t.Helper()
	raw, err := srv.client().PathConfig(requestContext(t), name)
	mustNoError(t, err)
	return decodeObject(t, raw)
}

// assertSameExcept fails the test unless before and after hold the same keys with equal values,
// apart from the listed keys.
func assertSameExcept(t *testing.T, before, after map[string]any, changed ...string) {
	t.Helper()
	skip := map[string]bool{}
	for _, key := range changed {
		skip[key] = true
	}
	for key, want := range before {
		if skip[key] {
			continue
		}
		if got, ok := after[key]; !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v, want %v (it was not part of the change)", key, got, want)
		}
	}
	if len(after) != len(before) {
		t.Errorf("field count changed from %d to %d", len(before), len(after))
	}
}

// isNotFound reports whether err is the client's ErrNotFound.
func isNotFound(err error) bool {
	return errors.Is(err, mtx.ErrNotFound)
}

// apiStatus returns the HTTP status of an APIError, or 0 when err is not one.
func apiStatus(err error) int {
	var apiErr mtx.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Status
	}
	return 0
}

// apiMessage returns the message of an APIError, or "" when err is not one.
func apiMessage(err error) string {
	var apiErr mtx.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Message
	}
	return ""
}
