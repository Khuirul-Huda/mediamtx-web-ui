package httpapi

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// pathConfigBody encodes the settings mtx-ui wants a managed channel's path to hold. A channel
// without a source publishes to its path.
func pathConfigBody(ch store.Channel, extras extraSettings) (json.RawMessage, error) {
	settings, err := pathSettings(ch, extras)
	if err != nil {
		return nil, err
	}
	return encodeObject(settings)
}

// pathSettings returns the MediaMTX keys of a managed channel: its source and record, then its extras.
func pathSettings(ch store.Channel, extras extraSettings) (map[string]json.RawMessage, error) {
	source := ch.Source
	if source == "" {
		source = publisherSource
	}
	settings := make(map[string]json.RawMessage, len(extras)+2)
	for key, value := range extras {
		settings[key] = value
	}
	settings[keySource] = encodeScalar(source)
	settings[keyRecord] = encodeScalar(ch.Record)
	return settings, nil
}

// changedKeys returns the desired keys whose value differs from the live config. Only these are sent,
// because a PATCH that changes a live path restarts it.
func changedKeys(live, desired map[string]json.RawMessage) map[string]json.RawMessage {
	changed := make(map[string]json.RawMessage)
	for key, want := range desired {
		if !sameJSON(live[key], want) {
			changed[key] = want
		}
	}
	return changed
}

// sameJSON reports whether two JSON values are equal; a missing value only equals another missing value.
func sameJSON(a, b json.RawMessage) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// decodeObject reads a JSON object into its raw fields.
func decodeObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if len(raw) == 0 {
		return fields, nil
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decoding object: %w", err)
	}
	return fields, nil
}

// encodeObject encodes raw fields as one JSON object, with keys sorted.
func encodeObject(fields map[string]json.RawMessage) (json.RawMessage, error) {
	body, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("encoding object: %w", err)
	}
	return body, nil
}

// encodeScalar encodes a string or bool. Those always encode, so the error is not reported.
func encodeScalar(value any) json.RawMessage {
	raw, _ := json.Marshal(value)
	return raw
}
