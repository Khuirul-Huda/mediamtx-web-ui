package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// AuditEntry is one row of the audit log.
type AuditEntry struct {
	ID      int64
	At      time.Time
	Actor   string
	Action  string
	Target  string
	IP      string
	Outcome string // "ok" | "denied" | "error"
	Detail  string // JSON text, may be ""
}

// AuditQuery filters and pages the audit log. BeforeID 0 starts at the newest
// entry. Limit 0 means 100 and other values are clamped to 1..500. Action matches
// as a prefix, so "auth." matches "auth.login".
type AuditQuery struct {
	BeforeID int64
	Limit    int
	Actor    string
	Action   string
}

const (
	defaultAuditLimit = 100
	maxAuditLimit     = 500

	auditSelectSQL = `SELECT id, at, actor, action, target, ip, outcome, detail FROM audit WHERE 1 = 1`
	auditBeforeSQL = ` AND id < ?`
	auditActorSQL  = ` AND actor = ?`
	auditActionSQL = ` AND substr(action, 1, length(?)) = ?`
	auditOrderSQL  = ` ORDER BY id DESC LIMIT ?`

	insertAuditSQL = `INSERT INTO audit (at, actor, action, target, ip, outcome, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`
	pruneAuditSQL = `DELETE FROM audit WHERE at < ?`
)

// AppendAudit records an entry and returns its id.
func (s *Store) AppendAudit(ctx context.Context, e AuditEntry) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, insertAuditSQL,
		toMillis(e.At), e.Actor, e.Action, e.Target, e.IP, e.Outcome, e.Detail).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("appending audit entry: %w", err)
	}
	return id, nil
}

// ListAudit returns audit entries newest first, filtered and paged by q.
func (s *Store) ListAudit(ctx context.Context, q AuditQuery) ([]AuditEntry, error) {
	query, args := auditQuery(q)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing audit: %w", err)
	}
	return collectRows(rows, scanAudit)
}

// PruneAudit deletes entries recorded before olderThan and returns how many were deleted.
func (s *Store) PruneAudit(ctx context.Context, olderThan time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, pruneAuditSQL, toMillis(olderThan))
	if err != nil {
		return 0, fmt.Errorf("pruning audit: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("reading affected rows: %w", err)
	}
	return n, nil
}

// auditQuery assembles the list query. Only fixed clause constants are joined
// into the SQL; every user-supplied value is bound as a parameter.
func auditQuery(q AuditQuery) (string, []any) {
	var b strings.Builder
	b.WriteString(auditSelectSQL)
	args := make([]any, 0, 4)
	if q.BeforeID > 0 {
		b.WriteString(auditBeforeSQL)
		args = append(args, q.BeforeID)
	}
	if q.Actor != "" {
		b.WriteString(auditActorSQL)
		args = append(args, q.Actor)
	}
	if q.Action != "" {
		b.WriteString(auditActionSQL)
		args = append(args, q.Action, q.Action)
	}
	b.WriteString(auditOrderSQL)
	args = append(args, clampAuditLimit(q.Limit))
	return b.String(), args
}

func clampAuditLimit(n int) int {
	if n == 0 {
		return defaultAuditLimit
	}
	return min(max(n, 1), maxAuditLimit)
}

func scanAudit(row rowScanner) (AuditEntry, error) {
	var (
		e    AuditEntry
		atMs int64
	)
	err := row.Scan(&e.ID, &atMs, &e.Actor, &e.Action, &e.Target, &e.IP, &e.Outcome, &e.Detail)
	if err != nil {
		return AuditEntry{}, err
	}
	e.At = fromMillis(atMs)
	return e, nil
}
