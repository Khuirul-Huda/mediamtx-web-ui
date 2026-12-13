package mtx

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func TestPatchGlobalConfigSendsPATCHWithJSONBody(t *testing.T) {
	// Arrange
	patch := []byte(`{"logLevel":"debug"}`)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodPatch, "/v3/config/global/patch")
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != string(patch) {
			t.Errorf("body = %s, want %s", body, patch)
		}
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.PatchGlobalConfig(context.Background(), patch)

	// Assert
	if err != nil {
		t.Fatalf("PatchGlobalConfig: %v", err)
	}
}

func TestPathDefaultsUsesHyphenatedEndpoint(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/v3/config/path-defaults/get")
		reply(w, http.StatusOK, `{"source":"publisher"}`)
	})

	// Act
	raw, err := c.PathDefaults(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("PathDefaults: %v", err)
	}
	if string(raw) != `{"source":"publisher"}` {
		t.Errorf("raw = %s", raw)
	}
}

func TestPathConfigsReturnsRawItemsAcrossPages(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodGet, "/v3/config/paths/list")
		reply(w, http.StatusOK, `{"itemCount":2,"pageCount":1,"items":[{"name":"cam/a"},{"name":"cam/b","record":true}]}`)
	})

	// Act
	items, err := c.PathConfigs(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("PathConfigs: %v", err)
	}
	if len(items) != 2 || string(items[1]) != `{"name":"cam/b","record":true}` {
		t.Errorf("items = %s", items)
	}
}

func TestAddPathConfigPostsBodyToNameEndpoint(t *testing.T) {
	// Arrange
	conf := []byte(`{"source":"publisher"}`)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodPost, "/v3/config/paths/add/cam/front")
		body, _ := io.ReadAll(r.Body)
		if string(body) != string(conf) {
			t.Errorf("body = %s, want %s", body, conf)
		}
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.AddPathConfig(context.Background(), "cam/front", conf)

	// Assert
	if err != nil {
		t.Fatalf("AddPathConfig: %v", err)
	}
}

func TestDeletePathConfigSendsDELETE(t *testing.T) {
	// Arrange
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		expectRoute(t, r, http.MethodDelete, "/v3/config/paths/delete/cam/front")
		reply(w, http.StatusOK, `{"status":"ok"}`)
	})

	// Act
	err := c.DeletePathConfig(context.Background(), "cam/front")

	// Assert
	if err != nil {
		t.Fatalf("DeletePathConfig: %v", err)
	}
}
