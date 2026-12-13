// Package monitor builds the curl hooks that MediaMTX runs to report connections, viewers and recording
// segments to mtx-ui, and checks the tokens that authenticate those hooks. It has no I/O of its own.
package monitor

// Kind names one monitored occurrence. Its string form is also the URL segment that receives it.
type Kind string

// The kinds of event mtx-ui monitors.
const (
	KindAvailable       Kind = "available"
	KindUnavailable     Kind = "unavailable"
	KindOnline          Kind = "online"
	KindOffline         Kind = "offline"
	KindRead            Kind = "read"
	KindUnread          Kind = "unread"
	KindSegmentCreate   Kind = "segment_create"
	KindSegmentComplete Kind = "segment_complete"
	KindConnect         Kind = "connect"
	KindDisconnect      Kind = "disconnect"
	KindProbe           Kind = "probe"
)

// AllKinds returns every kind in a fixed order.
func AllKinds() []Kind {
	return []Kind{
		KindAvailable, KindUnavailable, KindOnline, KindOffline, KindRead, KindUnread,
		KindSegmentCreate, KindSegmentComplete, KindConnect, KindDisconnect, KindProbe,
	}
}

// channelKinds returns the kinds that a channel path reports; they set the path's runOn keys.
func channelKinds() []Kind {
	return []Kind{
		KindAvailable, KindUnavailable, KindOnline, KindOffline, KindRead, KindUnread,
		KindSegmentCreate, KindSegmentComplete,
	}
}

// connectionKinds returns the kinds that the server-wide connections switch reports.
func connectionKinds() []Kind {
	return []Kind{KindConnect, KindDisconnect}
}

// IsKnownKind reports whether name is one of the kinds in AllKinds.
func IsKnownKind(name string) bool {
	for _, kind := range AllKinds() {
		if string(kind) == name {
			return true
		}
	}
	return false
}

// KeyOf returns the MediaMTX config key that runs the hook of kind, or "" for an unknown kind.
func KeyOf(kind Kind) string {
	switch kind {
	case KindAvailable:
		return "runOnAvailable"
	case KindUnavailable:
		return "runOnUnavailable"
	case KindOnline:
		return "runOnOnline"
	case KindOffline:
		return "runOnOffline"
	case KindRead:
		return "runOnRead"
	case KindUnread:
		return "runOnUnread"
	case KindSegmentCreate:
		return "runOnRecordSegmentCreate"
	case KindSegmentComplete:
		return "runOnRecordSegmentComplete"
	case KindConnect:
		return "runOnConnect"
	case KindDisconnect:
		return "runOnDisconnect"
	case KindProbe:
		return "runOnInit"
	default:
		return ""
	}
}

// variablesOf returns the MediaMTX environment variables a kind carries, in the order of its JSON body.
func variablesOf(kind Kind) []string {
	switch kind {
	case KindAvailable, KindUnavailable:
		return []string{"MTX_SOURCE_TYPE", "MTX_SOURCE_ID"}
	case KindOnline, KindOffline:
		return []string{"MTX_SOURCE_TYPE", "MTX_SOURCE_ID"}
	case KindRead, KindUnread:
		return []string{"MTX_READER_TYPE", "MTX_READER_ID"}
	case KindSegmentCreate:
		return []string{"MTX_SEGMENT_PATH"}
	case KindSegmentComplete:
		return []string{"MTX_SEGMENT_PATH", "MTX_SEGMENT_DURATION"}
	case KindConnect, KindDisconnect:
		return []string{"MTX_CONN_TYPE", "MTX_CONN_ID"}
	case KindProbe:
		return []string{"MTX_PATH"}
	default:
		return nil
	}
}

// fieldOf returns the JSON field name of a MediaMTX variable in an extended hook body.
func fieldOf(variable string) string {
	switch variable {
	case "MTX_SOURCE_TYPE":
		return "sourceType"
	case "MTX_SOURCE_ID":
		return "sourceId"
	case "MTX_READER_TYPE":
		return "readerType"
	case "MTX_READER_ID":
		return "readerId"
	case "MTX_SEGMENT_PATH":
		return "segmentPath"
	case "MTX_SEGMENT_DURATION":
		return "segmentDuration"
	case "MTX_CONN_TYPE":
		return "connType"
	case "MTX_CONN_ID":
		return "connId"
	case "MTX_PATH":
		return "path"
	default:
		return ""
	}
}

// IsConnectionKind reports whether kind is one of the server-wide connection events.
func IsConnectionKind(kind Kind) bool {
	return kind == KindConnect || kind == KindDisconnect
}
