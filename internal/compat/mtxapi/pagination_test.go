package mtxapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// configCount is how many path configs the pagination test creates; it is more than one page of
// the smallest page size used below.
const configCount = 250

// TestPathConfigListReturnsEveryCreatedConfig proves that the list call returns all configs when
// there are more than one page's worth, by creating 250 configs and reading them back.
func TestPathConfigListReturnsEveryCreatedConfig(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	for i := 0; i < configCount; i++ {
		mustNoError(t, client.AddPathConfig(ctx, fmt.Sprintf("cam/p%03d", i), json.RawMessage(`{"source":"publisher"}`)))
	}

	all, err := client.PathConfigs(ctx)

	mustNoError(t, err)
	for i := 0; i < configCount; i++ {
		if name := fmt.Sprintf("cam/p%03d", i); !listHasName(all, name) {
			t.Fatalf("list is missing %s (got %d configs)", name, len(all))
		}
	}
}

// TestServerPagesListsOf100ItemsWhenAskedTo proves that MediaMTX pages its lists when asked for a
// small page, so the client's paging loop is needed against a real server.
func TestServerPagesListsOf100ItemsWhenAskedTo(t *testing.T) {
	srv := startServer(t, "")
	client := srv.client()
	ctx := requestContext(t)
	for i := 0; i < configCount; i++ {
		mustNoError(t, client.AddPathConfig(ctx, fmt.Sprintf("cam/q%03d", i), json.RawMessage(`{"source":"publisher"}`)))
	}

	var page struct {
		PageCount int `json:"pageCount"`
		ItemCount int `json:"itemCount"`
	}
	mustGetJSON(t, srv.api()+"/v3/config/paths/list?page=0&itemsPerPage=100", &page)

	if page.ItemCount < configCount || page.PageCount < 3 {
		t.Fatalf("itemCount = %d pageCount = %d, want at least %d items over 3 pages", page.ItemCount, page.PageCount, configCount)
	}
}

// mustGetJSON GETs url and decodes the JSON body into out, failing the test on a non-200 status.
func mustGetJSON(t *testing.T, url string, out any) {
	t.Helper()
	resp, err := http.Get(url)
	mustNoError(t, err)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d", url, resp.StatusCode)
	}
	mustNoError(t, json.NewDecoder(resp.Body).Decode(out))
}
