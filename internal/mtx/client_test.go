package mtx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const infoBody = `{"version":"v1.22.1","started":"2026-01-02T03:04:05Z"}`

func TestInfoSendsBasicAuthWhenCredentialsAreSet(t *testing.T) {
	// Arrange
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "secret" {
			t.Error("basic auth missing or wrong")
		}
		reply(w, http.StatusOK, infoBody)
	}))
	t.Cleanup(srv.Close)
	c := New(endpointsFor(srv.URL), Credentials{User: "admin", Pass: "secret"}, srv.Client())

	// Act
	info, err := c.Info(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.Version != "v1.22.1" {
		t.Errorf("Version = %q, want v1.22.1", info.Version)
	}
	wantStarted := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if !info.Started.Equal(wantStarted) {
		t.Errorf("Started = %v, want %v", info.Started, wantStarted)
	}
}

func TestInfoSendsNoAuthorizationHeaderWithoutCredentials(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, want none", got)
		}
		reply(w, http.StatusOK, infoBody)
	})

	// Act
	_, err := c.Info(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
}
