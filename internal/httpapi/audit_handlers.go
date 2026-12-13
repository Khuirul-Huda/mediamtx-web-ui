package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	// defaultAuditPage is the page size when the request names none.
	defaultAuditPage = 100
	// maxAuditPage caps the page size.
	maxAuditPage = 500
)

// auditItem is one audit entry as the admin UI reads it.
type auditItem struct {
	ID      int64           `json:"id"`
	At      time.Time       `json:"at"`
	Actor   string          `json:"actor"`
	Action  string          `json:"action"`
	Target  string          `json:"target"`
	IP      string          `json:"ip"`
	Outcome string          `json:"outcome"`
	Detail  json.RawMessage `json:"detail"`
}

// auditAnswer is one page of the audit log. Next is the id to pass as before, or null on the last page.
type auditAnswer struct {
	Items []auditItem `json:"items"`
	Next  *int64      `json:"next"`
}

// handleAudit answers one page of the audit log, newest first.
func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	query, ok := auditQueryFrom(w, r)
	if !ok {
		return
	}
	entries, err := s.cfg.Store.ListAudit(r.Context(), query)
	if err != nil {
		writeInternal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, auditPageAnswer(entries, query.Limit))
}

// auditQueryFrom reads the paging and filter parameters. Malformed numbers answer 400.
func auditQueryFrom(w http.ResponseWriter, r *http.Request) (store.AuditQuery, bool) {
	values := r.URL.Query()
	before, err := optionalInt(values.Get("before"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "before must be a whole number")
		return store.AuditQuery{}, false
	}
	limit, err := optionalInt(values.Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "limit must be a whole number")
		return store.AuditQuery{}, false
	}
	return store.AuditQuery{
		BeforeID: before,
		Limit:    pageLimit(limit),
		Actor:    values.Get("actor"),
		Action:   values.Get("action"),
	}, true
}

// optionalInt parses raw, treating the empty string as zero.
func optionalInt(raw string) (int64, error) {
	if raw == "" {
		return 0, nil
	}
	return strconv.ParseInt(raw, 10, 64)
}

// pageLimit turns a requested page size into the size used: zero means the default, anything else is clamped.
func pageLimit(requested int64) int {
	switch {
	case requested == 0:
		return defaultAuditPage
	case requested < 1:
		return 1
	case requested > maxAuditPage:
		return maxAuditPage
	}
	return int(requested)
}

// auditPageAnswer builds the answer for one page. A full page offers the next page after its last entry.
func auditPageAnswer(entries []store.AuditEntry, limit int) auditAnswer {
	items := make([]auditItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, auditItemOf(e))
	}
	answer := auditAnswer{Items: items}
	if len(entries) == limit {
		last := entries[len(entries)-1].ID
		answer.Next = &last
	}
	return answer
}

// auditItemOf maps a stored entry to its API shape. Detail is passed through only when it is valid JSON.
func auditItemOf(e store.AuditEntry) auditItem {
	var detail json.RawMessage
	if e.Detail != "" && json.Valid([]byte(e.Detail)) {
		detail = json.RawMessage(e.Detail)
	}
	return auditItem{
		ID: e.ID, At: e.At, Actor: e.Actor, Action: e.Action, Target: e.Target,
		IP: e.IP, Outcome: e.Outcome, Detail: detail,
	}
}
