package codecs

import "strings"

// recorderMarker prefixes the MediaMTX log line that says why a path is not recording.
const recorderMarker = "[recorder] "

// warningLevels are the MediaMTX log levels that explain a failure, as opposed to routine progress.
var warningLevels = []string{" WAR ", " ERR "}

// recorderMessage returns the last warning or error MediaMTX logged for path's recorder, or "" when there is none.
// Routine recorder lines such as "recording stopped" are ignored, so the cause is not hidden by the shutdown.
func recorderMessage(logText, path string) string {
	marker := "[path " + path + "] " + recorderMarker
	message := ""
	for _, line := range strings.Split(logText, "\n") {
		i := strings.Index(line, marker)
		if i >= 0 && isWarningLine(line[:i]) {
			message = line[i+len(marker):]
		}
	}
	return message
}

// isWarningLine reports whether a log line's prefix carries a warning or error level.
func isWarningLine(prefix string) bool {
	for _, level := range warningLevels {
		if strings.Contains(prefix, level) {
			return true
		}
	}
	return false
}
