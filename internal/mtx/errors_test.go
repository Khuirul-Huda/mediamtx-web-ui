package mtx

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestPathReturnsErrNotFoundForJSON404(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusNotFound, `{"status":"error","error":"path not found"}`)
	})

	// Act
	_, err := c.Path(context.Background(), "missing")

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Path error = %v, want ErrNotFound", err)
	}
}

func TestGlobalConfigReturnsErrNotFoundForTextBody404(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		replyText(w, http.StatusNotFound, "404 page not found")
	})

	// Act
	_, err := c.GlobalConfig(context.Background())

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GlobalConfig error = %v, want ErrNotFound", err)
	}
}

func TestDeletePathConfigReturnsAPIErrorWithJSONMessage(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusBadRequest, `{"status":"error","error":"invalid path"}`)
	})

	// Act
	err := c.DeletePathConfig(context.Background(), "cam")

	// Assert
	var apiErr APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want APIError", err)
	}
	if apiErr.Status != http.StatusBadRequest || apiErr.Message != "invalid path" {
		t.Errorf("APIError = %+v, want status 400 and message %q", apiErr, "invalid path")
	}
}
