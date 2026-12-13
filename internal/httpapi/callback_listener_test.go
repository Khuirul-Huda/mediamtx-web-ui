package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// testOnlyNetwork is the one network allowed to call the callbacks in the refusal test.
var testOnlyNetwork = netip.MustParsePrefix("10.0.0.0/8")

// serveCallbackListener sends r through the callback listener's handler and records the answer.
func serveCallbackListener(env *testEnv, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	env.server.CallbackHandler().ServeHTTP(rec, r)
	return rec
}

func TestMainListenerRefusesCallbackWithNotFoundWhenCallbackListenerIsSeparate(t *testing.T) {
	env := newTestServer(t)

	rec := env.serve(mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read")))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("main listener status = %d, want 404", rec.Code)
	}
}

func TestCallbackListenerAnswersCallbackWhenCallbackListenerIsSeparate(t *testing.T) {
	env := newTestServer(t)

	rec := serveCallbackListener(env, mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read")))

	if rec.Code != http.StatusOK {
		t.Fatalf("callback listener status = %d, want 200", rec.Code)
	}
}

func TestCallbackListenerServesNoOtherRoute(t *testing.T) {
	env := newTestServer(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)

	rec := serveCallbackListener(env, r)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("callback listener GET /api/v1/health status = %d, want 404", rec.Code)
	}
}

func TestCallbackListenerRefusesCallbackFromOutsideAllowedNetwork(t *testing.T) {
	env := newTestServer(t, withCallbackFrom(testOnlyNetwork))
	r := mtxAuthRequest(t, mtxBody("mtx-service", testServicePass, "read"))
	r.RemoteAddr = "198.51.100.99:40000"

	rec := serveCallbackListener(env, r)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 for a peer outside --auth-callback-from", rec.Code)
	}
}
