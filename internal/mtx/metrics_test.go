package mtx

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestMetricsReturnsPrometheusBody(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/metrics")
		replyText(w, http.StatusOK, "paths 3\n")
	})

	// Act
	body, err := c.Metrics(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Metrics: %v", err)
	}
	if string(body) != "paths 3\n" {
		t.Errorf("body = %q", body)
	}
}

func TestMetricsRejectsBodyLargerThanFourMiB(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		replyText(w, http.StatusOK, strings.Repeat("x", maxMetricsBody+1))
	})

	// Act
	_, err := c.Metrics(context.Background())

	// Assert
	if err == nil {
		t.Fatal("Metrics error = nil, want an error for an oversized body")
	}
}
