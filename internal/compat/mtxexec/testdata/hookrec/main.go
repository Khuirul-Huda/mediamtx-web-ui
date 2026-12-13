// Command hookrec is a test helper hook. It appends one JSON line to the file named by its
// first argument. The line holds the remaining argv and every MTX_*, RTSP_PORT and G<n>
// environment variable it inherited, so tests can see exactly what MediaMTX passed.
package main

import (
	"encoding/json"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// record is one hook invocation as written to the log file.
type record struct {
	Argv []string          `json:"argv"`
	Env  map[string]string `json:"env"`
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	if err := appendRecord(os.Args[1], record{Argv: os.Args[2:], Env: hookEnv()}); err != nil {
		os.Exit(1)
	}
	switch {
	case len(os.Args) > 2 && os.Args[2] == "fail":
		os.Exit(1)
	case len(os.Args) > 2 && os.Args[2] == "wait":
		waitForSignal(os.Args[1])
	}
}

// waitForSignal blocks until the process is signalled, then records which signal arrived.
func waitForSignal(file string) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	sig := <-signals
	_ = appendRecord(file, record{Argv: []string{"signalled", sig.String()}, Env: hookEnv()})
}

// hookEnv returns the environment variables the tests care about.
func hookEnv() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		key, value, _ := strings.Cut(kv, "=")
		if isWatched(key) {
			env[key] = value
		}
	}
	return env
}

// isWatched reports whether key is one the tests record.
func isWatched(key string) bool {
	return strings.HasPrefix(key, "MTX_") || key == "RTSP_PORT" || (len(key) > 1 && key[0] == 'G' && isDigits(key[1:]))
}

// isDigits reports whether s is a non-empty run of ASCII digits.
func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// appendRecord writes rec as one JSON line, creating the file when needed.
func appendRecord(file string, rec record) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}
