package store

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

// seedMonitorChannel creates a managed channel for the monitoring store tests.
func seedMonitorChannel(t *testing.T, s *Store, name, path string) Channel {
	t.Helper()
	created, err := s.CreateChannel(t.Context(), Channel{Name: name, Path: path, Source: "publisher", Managed: true})
	if err != nil {
		t.Fatalf("creating channel %s: %v", name, err)
	}
	return created
}

func TestNewChannelIsNotMonitored(t *testing.T) {
	s := openTestStore(t)
	created := seedMonitorChannel(t, s, "Cam", "cam")

	got, err := s.ChannelByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("ChannelByID: %v", err)
	}

	if got.Monitored {
		t.Error("a new channel is monitored, want off")
	}
}

func TestSetChannelMonitoredPersistsBothWays(t *testing.T) {
	s := openTestStore(t)
	created := seedMonitorChannel(t, s, "Cam", "cam")

	if err := s.SetChannelMonitored(t.Context(), created.ID, true); err != nil {
		t.Fatalf("SetChannelMonitored on: %v", err)
	}
	on, _ := s.ChannelByID(t.Context(), created.ID)
	if err := s.SetChannelMonitored(t.Context(), created.ID, false); err != nil {
		t.Fatalf("SetChannelMonitored off: %v", err)
	}
	off, _ := s.ChannelByID(t.Context(), created.ID)

	if !on.Monitored || off.Monitored {
		t.Errorf("monitored after on = %v, after off = %v; want true then false", on.Monitored, off.Monitored)
	}
}

func TestSetChannelMonitoredForUnknownChannelReturnsNotFound(t *testing.T) {
	s := openTestStore(t)

	err := s.SetChannelMonitored(t.Context(), 999, true)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestChannelByPathFindsTheChannel(t *testing.T) {
	s := openTestStore(t)
	created := seedMonitorChannel(t, s, "Cam", "cam")

	got, err := s.ChannelByPath(t.Context(), "cam")

	if err != nil || got.ID != created.ID {
		t.Fatalf("ChannelByPath = %+v, %v; want channel %d", got, err, created.ID)
	}
	if got.Source != "publisher" {
		t.Errorf("source = %q, want the opened source", got.Source)
	}
}

func TestChannelByPathUnknownReturnsNotFound(t *testing.T) {
	s := openTestStore(t)

	_, err := s.ChannelByPath(t.Context(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestAppendedMonitorEventsListNewestFirstWithDetails(t *testing.T) {
	s := openTestStore(t)
	at := time.UnixMilli(1_700_000_000_000)
	first := mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "online", At: at, Details: map[string]string{"sourceType": "rtspSession"}})
	second := mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "read", At: at.Add(time.Second), Details: map[string]string{"query": "a=b"}})

	got, err := s.ListMonitorEvents(t.Context(), MonitorQuery{Path: "cam", Limit: 10})

	if err != nil {
		t.Fatalf("ListMonitorEvents: %v", err)
	}
	if len(got) != 2 || got[0].ID != second || got[1].ID != first {
		t.Fatalf("order = %+v, want newest first", got)
	}
	if !reflect.DeepEqual(got[1].Details, map[string]string{"sourceType": "rtspSession"}) {
		t.Errorf("details = %v, want the stored map", got[1].Details)
	}
	if !got[1].At.Equal(at) {
		t.Errorf("at = %v, want %v", got[1].At, at)
	}
}

func TestMonitorEventQueryFiltersByPathAndKind(t *testing.T) {
	s := openTestStore(t)
	mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "read", At: time.Now()})
	mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "online", At: time.Now()})
	mustAppend(t, s, MonitorEvent{Path: "other", Kind: "read", At: time.Now()})

	got, err := s.ListMonitorEvents(t.Context(), MonitorQuery{Path: "cam", Kind: "read", Limit: 10})

	if err != nil || len(got) != 1 || got[0].Kind != "read" || got[0].Path != "cam" {
		t.Fatalf("filtered = %+v, %v; want the one cam read", got, err)
	}
}

func TestMonitorEventPagingUsesBeforeIDAndLimit(t *testing.T) {
	s := openTestStore(t)
	var ids []int64
	for i := 0; i < 5; i++ {
		ids = append(ids, mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "read", At: time.Now()}))
	}

	page, err := s.ListMonitorEvents(t.Context(), MonitorQuery{Path: "cam", BeforeID: ids[3], Limit: 2})

	if err != nil || len(page) != 2 || page[0].ID != ids[2] || page[1].ID != ids[1] {
		t.Fatalf("page = %+v, %v; want the two events before id %d", page, err, ids[3])
	}
}

func TestPruneMonitorEventsDeletesOnlyEventsOlderThanTheCutoff(t *testing.T) {
	s := openTestStore(t)
	cutoff := time.UnixMilli(1_700_000_000_000)
	mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "read", At: cutoff.Add(-time.Millisecond)})
	kept := mustAppend(t, s, MonitorEvent{Path: "cam", Kind: "read", At: cutoff})

	deleted, err := s.PruneMonitorEvents(t.Context(), cutoff)

	if err != nil || deleted != 1 {
		t.Fatalf("PruneMonitorEvents = %d, %v; want 1 deleted", deleted, err)
	}
	left, _ := s.ListMonitorEvents(t.Context(), MonitorQuery{Limit: 10})
	if len(left) != 1 || left[0].ID != kept {
		t.Errorf("left = %+v, want only event %d", left, kept)
	}
}

// mustAppend stores e and returns its id.
func mustAppend(t *testing.T, s *Store, e MonitorEvent) int64 {
	t.Helper()
	id, err := s.AppendMonitorEvent(t.Context(), e)
	if err != nil {
		t.Fatalf("AppendMonitorEvent: %v", err)
	}
	return id
}
