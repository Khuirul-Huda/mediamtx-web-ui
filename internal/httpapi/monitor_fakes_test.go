package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

// hookRunningMTX is a MediaMTX fake that runs the runOnInit of every path it adds, as MediaMTX does, by
// playing the command the way a shell-free MediaMTX would: each --variable must be set, and a curl that is
// too old for --variable (extended false) fails the whole command. A command that works posts to the
// callback handler, so enabling monitoring can be tested end to end without a real process.
type hookRunningMTX struct {
	*mediaFakeMTX
	callbacks http.Handler
	extended  bool
	vars      map[string]string
	delivered []string
}

// AddPathConfig adds the path, then runs its runOnInit command.
func (f *hookRunningMTX) AddPathConfig(ctx context.Context, name string, conf json.RawMessage) error {
	if err := f.mediaFakeMTX.AddPathConfig(ctx, name, conf); err != nil {
		return err
	}
	fields, err := decodeObject(conf)
	if err != nil {
		return err
	}
	var command string
	if raw, ok := fields["runOnInit"]; ok {
		if err := json.Unmarshal(raw, &command); err != nil {
			return err
		}
		f.runCurl(name, command)
	}
	return nil
}

// runCurl plays one hook command for path.
func (f *hookRunningMTX) runCurl(path, command string) {
	env := map[string]string{"MTX_PATH": path}
	for k, v := range f.vars {
		env[k] = v
	}
	var token, target, body string
	words := strings.Fields(command)
	for i := 0; i < len(words); i++ {
		switch word := words[i]; {
		case word == "--variable":
			if !f.extended || !envHas(env, strings.TrimPrefix(words[i+1], "%")) {
				return
			}
			i++
		case word == "--expand-data":
			body = expandFields(strings.Trim(words[i+1], "'"), env)
			i++
		case word == "-H" && strings.HasPrefix(words[i+1], monitor.HeaderName+":"):
			token = strings.TrimPrefix(words[i+1], monitor.HeaderName+":")
			i++
		case strings.HasPrefix(word, "http://"):
			target = word
		}
	}
	f.post(target, token, body)
}

// post delivers one hook to the callback handler, as the loopback peer MediaMTX would be.
func (f *hookRunningMTX) post(target, token, body string) {
	if f.callbacks == nil {
		return
	}
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set(monitor.HeaderName, token)
	req.RemoteAddr = "127.0.0.1:40000"
	f.delivered = append(f.delivered, target)
	f.callbacks.ServeHTTP(httptest.NewRecorder(), req)
}

// envHas reports whether env sets name.
func envHas(env map[string]string, name string) bool {
	_, ok := env[name]
	return ok
}

// expandFields replaces each {{NAME:json}} in body with the value of NAME.
func expandFields(body string, env map[string]string) string {
	for name, value := range env {
		body = strings.ReplaceAll(body, "{{"+name+":json}}", value)
	}
	return body
}
