package store

import (
	"context"
	"testing"
	"time"
)

const (
	testAuditDefaultLimit = 100
	testAuditMaxLimit     = 500
)

func appendAudit(t *testing.T, s *Store, actor, action string, at time.Time) int64 {
	t.Helper()
	id, err := s.AppendAudit(context.Background(), AuditEntry{
		At: at, Actor: actor, Action: action, Target: "t", IP: "192.0.2.1", Outcome: "ok", Detail: "{}",
	})
	if err != nil {
		t.Fatalf("AppendAudit(%s): %v", action, err)
	}
	return id
}

func TestListAuditReturnsNewestFirst(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	now := time.Now().UTC()
	first := appendAudit(t, s, "root", "auth.login", now)
	second := appendAudit(t, s, "root", "channel.create", now)

	// Act
	list, err := s.ListAudit(context.Background(), AuditQuery{})

	// Assert
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	if len(list) != 2 || list[0].ID != second || list[1].ID != first {
		t.Errorf("ListAudit ids = %+v, want [%d %d]", list, second, first)
	}
}

func TestListAuditPaginatesWithBeforeID(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	now := time.Now().UTC()
	for i := 0; i < 5; i++ {
		appendAudit(t, s, "root", "channel.update", now)
	}
	page1, err := s.ListAudit(context.Background(), AuditQuery{Limit: 2})
	if err != nil {
		t.Fatalf("ListAudit page 1: %v", err)
	}

	// Act
	page2, err := s.ListAudit(context.Background(), AuditQuery{BeforeID: page1[len(page1)-1].ID, Limit: 2})

	// Assert
	if err != nil {
		t.Fatalf("ListAudit page 2: %v", err)
	}
	if len(page2) != 2 || page2[0].ID >= page1[1].ID {
		t.Errorf("page2 = %+v, want two entries older than %d", page2, page1[1].ID)
	}
}

func TestListAuditFiltersByActionPrefix(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	now := time.Now().UTC()
	appendAudit(t, s, "root", "auth.login", now)
	appendAudit(t, s, "root", "auth.logout", now)
	appendAudit(t, s, "root", "channel.create", now)

	cases := []struct {
		action string
		want   int
	}{
		{"auth.", 2},
		{"auth.login", 1},
		{"channel", 1},
		{"auth.logins", 0},
	}
	for _, tc := range cases {
		// Act
		list, err := s.ListAudit(context.Background(), AuditQuery{Action: tc.action})

		// Assert
		if err != nil {
			t.Fatalf("ListAudit(action=%q): %v", tc.action, err)
		}
		if len(list) != tc.want {
			t.Errorf("ListAudit(action=%q) returned %d, want %d", tc.action, len(list), tc.want)
		}
	}
}

func TestListAuditFiltersByActor(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	now := time.Now().UTC()
	appendAudit(t, s, "alice", "auth.login", now)
	appendAudit(t, s, "bob", "auth.login", now)

	// Act
	list, err := s.ListAudit(context.Background(), AuditQuery{Actor: "bob"})

	// Assert
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	if len(list) != 1 || list[0].Actor != "bob" {
		t.Errorf("ListAudit(actor=bob) = %+v", list)
	}
}

func TestListAuditLimitDefaultsToHundredAndClampsToFiveHundred(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	now := time.Now().UTC()
	for i := 0; i < testAuditMaxLimit+100; i++ {
		appendAudit(t, s, "root", "auth.login", now)
	}

	cases := []struct {
		name  string
		limit int
		want  int
	}{
		{"zero uses default", 0, testAuditDefaultLimit},
		{"negative clamps to one", -5, 1},
		{"above maximum clamps", testAuditMaxLimit + 50, testAuditMaxLimit},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			list, err := s.ListAudit(context.Background(), AuditQuery{Limit: tc.limit})

			// Assert
			if err != nil {
				t.Fatalf("ListAudit: %v", err)
			}
			if len(list) != tc.want {
				t.Errorf("ListAudit(limit=%d) returned %d, want %d", tc.limit, len(list), tc.want)
			}
		})
	}
}

func TestPruneAuditDeletesEntriesOlderThanCutoff(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	cutoff := time.Now().UTC()
	appendAudit(t, s, "root", "auth.login", cutoff.Add(-time.Hour))
	appendAudit(t, s, "root", "auth.login", cutoff.Add(-time.Minute))
	appendAudit(t, s, "root", "auth.login", cutoff.Add(time.Minute))

	// Act
	n, err := s.PruneAudit(context.Background(), cutoff)

	// Assert
	if err != nil {
		t.Fatalf("PruneAudit: %v", err)
	}
	if n != 2 {
		t.Errorf("PruneAudit deleted %d, want 2", n)
	}
}
