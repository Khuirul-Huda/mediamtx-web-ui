package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtxtest"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	realOperator   = "operator"
	realViewer     = "viewer"
	realPassword   = "a long enough password for tests"
	realStreamPath = "cam"
	realStopWait   = 15 * time.Second
)

// TestRealMediaMTXStreamAuth runs mtx-ui and a real MediaMTX that asks mtx-ui to authorise every
// action through its HTTP auth callback. It skips unless MTXUI_MEDIAMTX_BIN names a MediaMTX binary.
func TestRealMediaMTXStreamAuth(t *testing.T) {
	binary := os.Getenv(mtxtest.BinaryEnv)
	if binary == "" {
		t.Skipf("set %s to a MediaMTX binary to run this test", mtxtest.BinaryEnv)
	}
	f := newRealFixture(t)
	f.startUI()
	f.startMediaMTX(binary)
	admin := f.setupAdmin()
	operatorToken := f.newStreamUser(admin, realOperator, store.RoleOperator)
	f.newStreamUser(admin, realViewer, store.RoleViewer)

	rtsp := "rtsp://" + f.mediaRTSP + "/" + realStreamPath
	assertPublishFails(t, withCredentials(rtsp, realOperator, "wrong-"+operatorToken))
	assertPublishSucceeds(t, withCredentials(rtsp, realOperator, operatorToken), admin)
	assertDeniedAuditRecorded(t, admin)
}

// realFixture holds the addresses of one mtx-ui and MediaMTX pair and the logs of mtx-ui.
type realFixture struct {
	t          *testing.T
	uiAddr     string
	callAddr   string
	mediaAPI   string
	mediaRTSP  string
	uiLog      lockedBuffer
	identities int // loopback addresses handed out so far
}

// newRealFixture picks free loopback ports up front, so each side can be configured with the other's address.
func newRealFixture(t *testing.T) *realFixture {
	t.Helper()
	return &realFixture{
		t:         t,
		uiAddr:    freeLoopbackAddr(t),
		callAddr:  freeLoopbackAddr(t),
		mediaAPI:  freeLoopbackAddr(t),
		mediaRTSP: freeLoopbackAddr(t),
	}
}

// startUI runs mtx-ui in this process and waits until it answers. It must run before MediaMTX:
// MediaMTX asks mtx-ui about every request, including its own readiness probe.
func (f *realFixture) startUI() {
	f.t.Setenv("MTXUI_MTX_USER", serviceUser)
	f.t.Setenv("MTXUI_MTX_PASS", servicePass)
	args := []string{"--listen", f.uiAddr, "--callback-listen", f.callAddr, "--data", f.t.TempDir(), "--mtx-api", "http://" + f.mediaAPI}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, args, io.Discard, &f.uiLog) }()
	f.t.Cleanup(func() {
		cancel()
		select {
		case code := <-done:
			if code != exitOK {
				f.t.Errorf("mtx-ui exited with %d: %s", code, f.uiLog.String())
			}
		case <-time.After(realStopWait):
			f.t.Error("mtx-ui did not stop")
		}
	})
	waitForHealth(f.t, f.uiBase()+"/api/v1/health")
}

// startMediaMTX runs the MediaMTX binary with a config that authorises through mtx-ui.
func (f *realFixture) startMediaMTX(binary string) {
	f.t.Helper()
	startProcess(f.t, binary, f.mediaMTXConfig())
	waitForMediaMTX(f.t, "http://"+f.mediaAPI)
}

// mediaMTXConfig is a minimal MediaMTX config whose only job is to authorise through mtx-ui.
func (f *realFixture) mediaMTXConfig() string {
	return fmt.Sprintf(`logLevel: warn
api: yes
apiAddress: %s
rtsp: yes
rtspAddress: %s
rtspTransports: [tcp]
rtmp: no
srt: no
hls: no
webrtc: no
moq: no
playback: no
metrics: no
pprof: no
authMethod: http
authHTTPAddress: http://%s/api/v1/mtx/auth
authHTTPExclude: []
paths:
  all_others:
`, f.mediaAPI, f.mediaRTSP, f.callAddr)
}

func (f *realFixture) uiBase() string {
	return "http://" + f.uiAddr
}

// loopbackClient returns a client that connects from its own 127.0.x.y address. mtx-ui limits sign-in
// attempts per client IP, so each identity gets a source address of its own.
func (f *realFixture) loopbackClient() *http.Client {
	f.identities++
	source := &net.TCPAddr{IP: net.IPv4(127, 0, 0, byte(f.identities+1))}
	dialer := &net.Dialer{LocalAddr: source}
	return &http.Client{Transport: &http.Transport{DialContext: dialer.DialContext}}
}

// setupAdmin registers the first administrator with the setup token from mtx-ui's console and signs in.
func (f *realFixture) setupAdmin() *apiClient {
	f.t.Helper()
	client := newAPIClient(f.t, f.uiBase(), f.loopbackClient())
	client.registerWithSetup(setupToken(f.t, f.uiLog.String()), adminName, adminPassword)
	client.login(adminName, adminPassword)
	return client
}

// newStreamUser creates a user through the admin API, enrols them and returns their stream token.
func (f *realFixture) newStreamUser(admin *apiClient, name string, role store.Role) string {
	f.t.Helper()
	data := admin.mustCall(http.StatusCreated, req(http.MethodPost, "/api/v1/users", map[string]string{
		"name": name,
		"role": string(role),
	}))
	var created struct {
		EnrollURL string `json:"enrollUrl"`
	}
	mustUnmarshal(f.t, data, &created)
	user := newAPIClient(f.t, f.uiBase(), f.loopbackClient())
	user.enroll(enrollToken(f.t, created.EnrollURL), realPassword)
	user.login(name, realPassword)
	var issued struct {
		Token string `json:"token"`
	}
	mustUnmarshal(f.t, user.mustCall(http.StatusOK, req(http.MethodPost, "/api/v1/me/stream-token", nil)), &issued)
	return issued.Token
}

// assertDeniedAuditRecorded checks that the refused publish reached the audit log.
func assertDeniedAuditRecorded(t *testing.T, admin *apiClient) {
	t.Helper()
	data := admin.mustCall(http.StatusOK, req(http.MethodGet, "/api/v1/audit?action=stream.denied", nil))
	if !strings.Contains(string(data), "stream.denied") {
		t.Fatalf("audit log = %s, want a stream.denied entry", data)
	}
}

// setupToken extracts the one-time setup token from mtx-ui's first-run console line.
func setupToken(t *testing.T, console string) string {
	t.Helper()
	match := setupTokenPattern.FindStringSubmatch(console)
	if match == nil {
		t.Fatalf("no setup token in console output: %s", console)
	}
	return match[1]
}

// enrollToken extracts the token from an enrollment link such as /#/enroll?token=abc.
func enrollToken(t *testing.T, link string) string {
	t.Helper()
	match := enrollTokenPattern.FindStringSubmatch(link)
	if match == nil {
		t.Fatalf("no enrollment token in %q", link)
	}
	return match[1]
}

// withCredentials puts user and password into an rtsp:// URL.
func withCredentials(rtsp, user, password string) string {
	return strings.Replace(rtsp, "rtsp://", "rtsp://"+user+":"+password+"@", 1)
}
