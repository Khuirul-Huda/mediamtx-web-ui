package mtx

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestWHEPPostSendsSDPAndReturnsLocation(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodPost, "/cam/front/whep")
		if got := r.Header.Get("Content-Type"); got != "application/sdp" {
			t.Errorf("Content-Type = %q, want application/sdp", got)
		}
		w.Header().Set("Location", "/cam/front/whep/sess-1")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "v=0")
	})
	req := WHEPRequest{Method: http.MethodPost, Path: "cam/front", ContentType: "application/sdp", Body: strings.NewReader("v=0 offer")}

	// Act
	resp, err := c.WHEP(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("WHEP: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || resp.Header.Get("Location") != "/cam/front/whep/sess-1" {
		t.Errorf("status = %d location = %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestWHEPDeleteUsesSessionURLAndForwardsIfMatch(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodDelete, "/cam/front/whep/sess-1")
		if got := r.Header.Get("If-Match"); got != "etag-1" {
			t.Errorf("If-Match = %q, want etag-1", got)
		}
		w.WriteHeader(http.StatusOK)
	})
	req := WHEPRequest{Method: http.MethodDelete, Path: "cam/front", Session: "sess-1", IfMatch: "etag-1"}

	// Act
	resp, err := c.WHEP(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("WHEP: %v", err)
	}
	resp.Body.Close()
}

func TestWHEPReturnsNon2xxResponseAsIs(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		replyText(w, http.StatusNotFound, "404 page not found")
	})
	req := WHEPRequest{Method: http.MethodPost, Path: "missing"}

	// Act
	resp, err := c.WHEP(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("WHEP error = %v, want the 404 response returned", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestWHEPRejectsGETWithoutRequest(t *testing.T) {
	// Arrange
	log := &requestLog{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		log.record(r)
	})
	req := WHEPRequest{Method: http.MethodGet, Path: "cam/front"}

	// Act
	_, err := c.WHEP(context.Background(), req)

	// Assert
	if !errors.Is(err, ErrBadMethod) {
		t.Fatalf("WHEP error = %v, want ErrBadMethod", err)
	}
	if n := log.count(); n != 0 {
		t.Errorf("requests = %d, want 0", n)
	}
}
