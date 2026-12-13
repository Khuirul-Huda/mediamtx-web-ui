package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// auditPage is the decoded answer of GET /api/v1/audit.
type auditPage struct {
	Items []struct {
		ID     int64           `json:"id"`
		Action string          `json:"action"`
		Detail json.RawMessage `json:"detail"`
	} `json:"items"`
	Next *int64 `json:"next"`
}

// fakeAuditPage scripts the store to return n entries with ids 9, 8, ... and records the query.
func fakeAuditPage(env *testEnv, n int, got *store.AuditQuery) {
	env.store.listAudit = func(_ context.Context, q store.AuditQuery) ([]store.AuditEntry, error) {
		*got = q
		entries := make([]store.AuditEntry, 0, n)
		for i := range n {
			entries = append(entries, store.AuditEntry{ID: int64(9 - i), Action: "auth.login", Detail: `{"role":"viewer"}`})
		}
		return entries, nil
	}
}

func TestAuditPassesFilterAndPagingToStore(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	var got store.AuditQuery
	fakeAuditPage(env, 0, &got)

	env.serve(withSessionCookie(getRequest("/api/v1/audit?before=10&limit=2&actor=alice&action=auth.")))

	want := store.AuditQuery{BeforeID: 10, Limit: 2, Actor: "alice", Action: "auth."}
	if got != want {
		t.Fatalf("query = %+v, want %+v", got, want)
	}
}

func TestAuditDefaultsToHundredEntriesAndClampsToFiveHundred(t *testing.T) {
	cases := []struct {
		name, target string
		want         int
	}{
		{"no limit means one hundred", "/api/v1/audit", 100},
		{"huge limit is clamped", "/api/v1/audit?limit=100000", 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			var got store.AuditQuery
			fakeAuditPage(env, 0, &got)

			env.serve(withSessionCookie(getRequest(tc.target)))

			if got.Limit != tc.want {
				t.Fatalf("limit = %d, want %d", got.Limit, tc.want)
			}
		})
	}
}

func TestAuditNextIsLastIDOnlyWhenPageIsFull(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		returned int
		wantNext *int64
	}{
		{"full page points at its last entry", "/api/v1/audit?limit=2", 2, ptr(int64(8))},
		{"short page has no next", "/api/v1/audit?limit=5", 2, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)
			var got store.AuditQuery
			fakeAuditPage(env, tc.returned, &got)

			rec := env.serve(withSessionCookie(getRequest(tc.target)))

			var page auditPage
			decodeBody(t, rec, &page)
			if (page.Next == nil) != (tc.wantNext == nil) || (page.Next != nil && *page.Next != *tc.wantNext) {
				t.Fatalf("next = %v, want %v", page.Next, tc.wantNext)
			}
		})
	}
}

func TestAuditDetailIsReturnedAsJSONObject(t *testing.T) {
	env := newTestServer(t)
	adminSession(env)
	var got store.AuditQuery
	fakeAuditPage(env, 1, &got)

	rec := env.serve(withSessionCookie(getRequest("/api/v1/audit")))

	var page auditPage
	decodeBody(t, rec, &page)
	if len(page.Items) != 1 || string(page.Items[0].Detail) != `{"role":"viewer"}` {
		t.Fatalf("items = %+v, want the detail as a JSON object", page.Items)
	}
}

func TestAuditRejectsNonNumericPaging(t *testing.T) {
	cases := []string{"/api/v1/audit?before=abc", "/api/v1/audit?limit=ten"}
	for _, target := range cases {
		t.Run(target, func(t *testing.T) {
			env := newTestServer(t)
			adminSession(env)

			rec := env.serve(withSessionCookie(getRequest(target)))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}

// ptr returns a pointer to v, for optional fields in test tables.
func ptr[T any](v T) *T { return &v }
