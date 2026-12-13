package httpapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
)

func TestMonitoringTokenIsMaskedInConfigViews(t *testing.T) {
	token := monitor.Token(make([]byte, 32), "cam")
	command := "curl -fsS -m 5 -X POST -H " + monitor.HeaderName + ":" + token + " http://127.0.0.1:9180/x?path=cam"
	raw, _ := json.Marshal(map[string]string{"runOnRead": command})

	masked, err := redactSecrets(raw)
	if err != nil {
		t.Fatalf("redactSecrets: %v", err)
	}
	out, _ := json.Marshal(masked)

	if strings.Contains(string(out), token) {
		t.Fatalf("view leaks the hook token: %s", out)
	}
	if !strings.Contains(string(out), monitor.HeaderName+":"+redactedPassword) {
		t.Errorf("view = %s, want the token replaced by the mask", out)
	}
}
