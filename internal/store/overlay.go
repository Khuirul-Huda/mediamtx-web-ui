package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/secretbox"
)

// Overlay scopes name the MediaMTX configuration that an overlay row belongs to.
const (
	OverlayGlobal       = "global"
	OverlayPathDefaults = "pathdefaults"
	OverlayPath         = "path"
)

const (
	overlayTable        = "mtx_overlay"
	overlayValueColumn  = "value"
	overlayBaseColumn   = "base"
	overlayKeySeparator = "\x00"
	overlayColumns      = `scope, name, key, value, base`
	upsertOverlaySQL    = `INSERT INTO mtx_overlay (scope, name, key, value, base) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (scope, name, key) DO UPDATE SET value = excluded.value`
	selectOverlayEntrySQL = `SELECT ` + overlayColumns + ` FROM mtx_overlay WHERE scope = ? AND name = ? AND key = ?`
	selectOverlayScopeSQL = `SELECT ` + overlayColumns + ` FROM mtx_overlay WHERE scope = ? AND name = ? ORDER BY key`
	deleteOverlayEntrySQL = `DELETE FROM mtx_overlay WHERE scope = ? AND name = ? AND key = ?`
	deleteOverlayPathSQL  = `DELETE FROM mtx_overlay WHERE scope = 'path' AND name = ?`
)

// OverlayEntry is one MediaMTX setting that mtx-ui changed. Value and Base hold JSON.
// Base is the value before mtx-ui first changed the setting, and nil for a path that
// mtx-ui created, so that deleting the path is all that is needed to undo it.
type OverlayEntry struct {
	Scope string
	Name  string
	Key   string
	Value json.RawMessage
	Base  json.RawMessage
}

// PutOverlay stores the value of an entry. An existing entry keeps its first base.
func (s *Store) PutOverlay(ctx context.Context, e OverlayEntry) error {
	sealedValue, err := s.sealOverlay(e, overlayValueColumn, e.Value)
	if err != nil {
		return fmt.Errorf("sealing overlay %s: %w", e.Key, err)
	}
	sealedBase, err := s.sealOverlay(e, overlayBaseColumn, e.Base)
	if err != nil {
		return fmt.Errorf("sealing overlay base %s: %w", e.Key, err)
	}
	if _, err := s.db.ExecContext(ctx, upsertOverlaySQL, e.Scope, e.Name, e.Key, sealedValue, sealedBase); err != nil {
		return fmt.Errorf("writing overlay %s: %w", e.Key, err)
	}
	return nil
}

// OverlayEntry returns the entry for one key, or ErrNotFound.
func (s *Store) OverlayEntry(ctx context.Context, scope, name, key string) (OverlayEntry, error) {
	row := s.db.QueryRowContext(ctx, selectOverlayEntrySQL, scope, name, key)
	sealed, err := scanOverlay(row)
	if err != nil {
		return OverlayEntry{}, fmt.Errorf("reading overlay %s: %w", key, notFound(err))
	}
	return s.openOverlay(sealed)
}

// OverlayEntries returns the entries of one scope and name ordered by key.
func (s *Store) OverlayEntries(ctx context.Context, scope, name string) ([]OverlayEntry, error) {
	rows, err := s.db.QueryContext(ctx, selectOverlayScopeSQL, scope, name)
	if err != nil {
		return nil, fmt.Errorf("listing overlay: %w", err)
	}
	sealed, err := collectRows(rows, scanOverlay)
	if err != nil {
		return nil, fmt.Errorf("listing overlay: %w", err)
	}
	out := make([]OverlayEntry, 0, len(sealed))
	for _, row := range sealed {
		e, err := s.openOverlay(row)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// DeleteOverlayEntry removes one entry, or returns ErrNotFound.
func (s *Store) DeleteOverlayEntry(ctx context.Context, scope, name, key string) error {
	if err := s.execOne(ctx, deleteOverlayEntrySQL, scope, name, key); err != nil {
		return fmt.Errorf("deleting overlay %s: %w", key, err)
	}
	return nil
}

// DeleteOverlayPath removes every entry of the path named name.
func (s *Store) DeleteOverlayPath(ctx context.Context, name string) error {
	if _, err := s.db.ExecContext(ctx, deleteOverlayPathSQL, name); err != nil {
		return fmt.Errorf("deleting overlay of path %s: %w", name, err)
	}
	return nil
}

// sealedOverlay is an entry as stored: value and base are sealed, base is nil when NULL.
type sealedOverlay struct {
	OverlayEntry
	value, base []byte
}

func scanOverlay(row rowScanner) (sealedOverlay, error) {
	var (
		out        sealedOverlay
		value, raw []byte
	)
	if err := row.Scan(&out.Scope, &out.Name, &out.Key, &value, &raw); err != nil {
		return sealedOverlay{}, err
	}
	out.value, out.base = value, raw
	return out, nil
}

// openOverlay decrypts the stored value and base of an entry.
func (s *Store) openOverlay(row sealedOverlay) (OverlayEntry, error) {
	e := row.OverlayEntry
	value, err := s.box.Open(string(row.value), overlayAAD(e, overlayValueColumn))
	if err != nil {
		return OverlayEntry{}, fmt.Errorf("opening overlay %s: %w", e.Key, err)
	}
	e.Value = value
	if row.base == nil {
		return e, nil
	}
	base, err := s.box.Open(string(row.base), overlayAAD(e, overlayBaseColumn))
	if err != nil {
		return OverlayEntry{}, fmt.Errorf("opening overlay base %s: %w", e.Key, err)
	}
	e.Base = base
	return e, nil
}

// sealOverlay seals one JSON column of e; a nil value stays NULL.
func (s *Store) sealOverlay(e OverlayEntry, column string, value []byte) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	sealed, err := s.box.Seal(value, overlayAAD(e, column))
	if err != nil {
		return nil, err
	}
	return []byte(sealed), nil
}

// overlayAAD binds a sealed value to its row, so a value moved to another row will not open.
func overlayAAD(e OverlayEntry, column string) string {
	rowKey := strings.Join([]string{e.Scope, e.Name, e.Key}, overlayKeySeparator)
	return secretbox.AAD(overlayTable, column, rowKey)
}
