package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	selectChannelByPathSQL = `SELECT ` + channelColumns + ` FROM channels WHERE path = ?`
	setChannelMonitoredSQL = `UPDATE channels SET monitored = ? WHERE id = ?`
	appendMonitorEventSQL  = `INSERT INTO monitor_events (path, event, at, details) VALUES (?, ?, ?, ?)`
	listMonitorEventsSQL   = `SELECT id, path, event, at, details FROM monitor_events
		WHERE (? = '' OR path = ?) AND (? = '' OR event = ?) AND (? = 0 OR id < ?)
		ORDER BY id DESC LIMIT ?`
	pruneMonitorEventsSQL = `DELETE FROM monitor_events WHERE at < ?`
)

// MonitorEvent is one stored monitoring event. At is in unix milliseconds in the table.
type MonitorEvent struct {
	ID      int64
	Path    string
	Kind    string
	At      time.Time
	Details map[string]string
}

// MonitorQuery selects stored events. An empty Path or Kind matches all, a zero BeforeID starts from the newest,
// and Limit bounds the page.
type MonitorQuery struct {
	Path     string
	Kind     string
	BeforeID int64
	Limit    int
}

// ChannelByPath returns the channel with the given path, or ErrNotFound.
func (s *Store) ChannelByPath(ctx context.Context, path string) (Channel, error) {
	c, err := scanChannel(s.db.QueryRowContext(ctx, selectChannelByPathSQL, path))
	if err != nil {
		return Channel{}, fmt.Errorf("querying channel by path: %w", notFound(err))
	}
	if err := s.openChannel(&c); err != nil {
		return Channel{}, err
	}
	return c, nil
}

// SetChannelMonitored sets whether monitoring is on for the channel with id, or returns ErrNotFound.
func (s *Store) SetChannelMonitored(ctx context.Context, id int64, monitored bool) error {
	if err := s.execOne(ctx, setChannelMonitoredSQL, boolToInt(monitored), id); err != nil {
		return fmt.Errorf("setting monitoring of channel %d: %w", id, err)
	}
	return nil
}

// AppendMonitorEvent stores e and returns its id.
func (s *Store) AppendMonitorEvent(ctx context.Context, e MonitorEvent) (int64, error) {
	details, err := json.Marshal(e.Details)
	if err != nil {
		return 0, fmt.Errorf("encoding monitor event details: %w", err)
	}
	res, err := s.db.ExecContext(ctx, appendMonitorEventSQL, e.Path, e.Kind, toMillis(e.At), string(details))
	if err != nil {
		return 0, fmt.Errorf("writing monitor event: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("reading monitor event id: %w", err)
	}
	return id, nil
}

// ListMonitorEvents returns one page of stored events, newest first.
func (s *Store) ListMonitorEvents(ctx context.Context, q MonitorQuery) ([]MonitorEvent, error) {
	rows, err := s.db.QueryContext(ctx, listMonitorEventsSQL,
		q.Path, q.Path, q.Kind, q.Kind, q.BeforeID, q.BeforeID, q.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing monitor events: %w", err)
	}
	events, err := collectRows(rows, scanMonitorEvent)
	if err != nil {
		return nil, fmt.Errorf("listing monitor events: %w", err)
	}
	return events, nil
}

// PruneMonitorEvents deletes the events older than before and returns how many it deleted.
func (s *Store) PruneMonitorEvents(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, pruneMonitorEventsSQL, toMillis(before))
	if err != nil {
		return 0, fmt.Errorf("pruning monitor events: %w", err)
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("counting pruned monitor events: %w", err)
	}
	return deleted, nil
}

// scanMonitorEvent reads one row of listMonitorEventsSQL.
func scanMonitorEvent(row rowScanner) (MonitorEvent, error) {
	var (
		e       MonitorEvent
		atMs    int64
		details string
	)
	if err := row.Scan(&e.ID, &e.Path, &e.Kind, &atMs, &details); err != nil {
		return MonitorEvent{}, err
	}
	e.At = fromMillis(atMs)
	if err := json.Unmarshal([]byte(details), &e.Details); err != nil {
		return MonitorEvent{}, fmt.Errorf("decoding monitor event details: %w", err)
	}
	return e, nil
}
