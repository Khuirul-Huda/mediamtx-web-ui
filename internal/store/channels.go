package store

import (
	"context"
	"fmt"
	"time"
)

// Channel is a video stream exposed through a MediaMTX path.
type Channel struct {
	ID          int64
	Name        string
	Path        string
	Source      string
	Description string
	Record      bool
	Managed     bool // Managed: mtx-ui created the MediaMTX path config
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const channelColumns = `id, name, path, source, description, record, managed, created_at, updated_at`

const (
	insertChannelSQL = `INSERT INTO channels (name, path, source, description, record, managed, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING ` + channelColumns
	selectChannelSQL  = `SELECT ` + channelColumns + ` FROM channels WHERE id = ?`
	selectChannelsSQL = `SELECT ` + channelColumns + ` FROM channels ORDER BY name, id`
	updateChannelSQL  = `UPDATE channels SET name = ?, path = ?, source = ?, description = ?,
		record = ?, managed = ?, updated_at = ? WHERE id = ? RETURNING ` + channelColumns
	deleteChannelSQL = `DELETE FROM channels WHERE id = ?`
)

// CreateChannel inserts a channel and returns it with its id and timestamps.
// It returns ErrConflict when the name or path is taken.
func (s *Store) CreateChannel(ctx context.Context, c Channel) (Channel, error) {
	now := toMillis(time.Now())
	row := s.db.QueryRowContext(ctx, insertChannelSQL,
		c.Name, c.Path, c.Source, c.Description,
		boolToInt(c.Record), boolToInt(c.Managed), now, now)
	created, err := scanChannel(row)
	if err != nil {
		return Channel{}, fmt.Errorf("creating channel: %w", mapUnique(err))
	}
	return created, nil
}

// ChannelByID returns the channel with the given id, or ErrNotFound.
func (s *Store) ChannelByID(ctx context.Context, id int64) (Channel, error) {
	c, err := scanChannel(s.db.QueryRowContext(ctx, selectChannelSQL, id))
	if err != nil {
		return Channel{}, fmt.Errorf("querying channel: %w", notFound(err))
	}
	return c, nil
}

// ListChannels returns all channels ordered by name.
func (s *Store) ListChannels(ctx context.Context) ([]Channel, error) {
	rows, err := s.db.QueryContext(ctx, selectChannelsSQL)
	if err != nil {
		return nil, fmt.Errorf("listing channels: %w", err)
	}
	return collectRows(rows, scanChannel)
}

// UpdateChannel writes the editable fields of the channel with c.ID and returns the
// stored row. It returns ErrNotFound when no channel matched and ErrConflict on a
// duplicate name or path.
func (s *Store) UpdateChannel(ctx context.Context, c Channel) (Channel, error) {
	row := s.db.QueryRowContext(ctx, updateChannelSQL,
		c.Name, c.Path, c.Source, c.Description,
		boolToInt(c.Record), boolToInt(c.Managed), toMillis(time.Now()), c.ID)
	updated, err := scanChannel(row)
	if err != nil {
		return Channel{}, fmt.Errorf("updating channel: %w", mapUnique(notFound(err)))
	}
	return updated, nil
}

// DeleteChannel removes a channel, or returns ErrNotFound.
func (s *Store) DeleteChannel(ctx context.Context, id int64) error {
	if err := s.execOne(ctx, deleteChannelSQL, id); err != nil {
		return fmt.Errorf("deleting channel: %w", err)
	}
	return nil
}

func scanChannel(row rowScanner) (Channel, error) {
	var (
		c                  Channel
		record, managed    int
		createdMs, updated int64
	)
	err := row.Scan(&c.ID, &c.Name, &c.Path, &c.Source, &c.Description,
		&record, &managed, &createdMs, &updated)
	if err != nil {
		return Channel{}, err
	}
	c.Record = record != 0
	c.Managed = managed != 0
	c.CreatedAt = fromMillis(createdMs)
	c.UpdatedAt = fromMillis(updated)
	return c, nil
}
