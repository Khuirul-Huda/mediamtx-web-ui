package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// pathConfig is the MediaMTX path config that mtx-ui writes for a managed channel.
type pathConfig struct {
	Source string `json:"source"`
	Record bool   `json:"record"`
}

// ReconcileChannels re-adds the MediaMTX path config of every managed channel that lacks one,
// because MediaMTX forgets API changes on restart. It returns how many configs it added.
func (s *Server) ReconcileChannels(ctx context.Context) (int, error) {
	channels, err := s.cfg.Store.ListChannels(ctx)
	if err != nil {
		return 0, fmt.Errorf("reconciling channels: %w", wrapStoreError(err))
	}
	added := 0
	for _, ch := range channels {
		if !ch.Managed {
			continue
		}
		restored, err := s.addMissingPathConfig(ctx, ch)
		if err != nil {
			return added, fmt.Errorf("restoring path %s: %w", ch.Path, err)
		}
		if restored {
			added++
		}
	}
	return added, nil
}

// addMissingPathConfig adds the config of ch when MediaMTX has none, and reports whether it did.
func (s *Server) addMissingPathConfig(ctx context.Context, ch store.Channel) (bool, error) {
	_, err := s.cfg.MTX.PathConfig(ctx, ch.Path)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, mtx.ErrNotFound) {
		return false, err
	}
	body, err := pathConfigBody(ch)
	if err != nil {
		return false, err
	}
	if err := s.cfg.MTX.AddPathConfig(ctx, ch.Path, body); err != nil {
		return false, err
	}
	return true, nil
}

// ensurePathConfig patches the config of ch's path when it exists and adds it otherwise.
// It reports whether it added the config.
func (s *Server) ensurePathConfig(ctx context.Context, ch store.Channel) (bool, error) {
	body, err := pathConfigBody(ch)
	if err != nil {
		return false, err
	}
	_, err = s.cfg.MTX.PathConfig(ctx, ch.Path)
	switch {
	case err == nil:
		return false, s.cfg.MTX.PatchPathConfig(ctx, ch.Path, body)
	case errors.Is(err, mtx.ErrNotFound):
		if err := s.cfg.MTX.AddPathConfig(ctx, ch.Path, body); err != nil {
			return false, err
		}
		return true, nil
	default:
		return false, err
	}
}

// syncChannelConfig makes the MediaMTX config follow an updated channel.
func (s *Server) syncChannelConfig(ctx context.Context, old, next store.Channel) error {
	if old.Managed && (!next.Managed || old.Path != next.Path) {
		if err := s.deletePathConfig(ctx, old.Path); err != nil {
			return err
		}
	}
	if !next.Managed {
		return nil
	}
	_, err := s.ensurePathConfig(ctx, next)
	return err
}

// deletePathConfig removes the config of name; a config that is already gone is not an error.
func (s *Server) deletePathConfig(ctx context.Context, name string) error {
	err := s.cfg.MTX.DeletePathConfig(ctx, name)
	if errors.Is(err, mtx.ErrNotFound) {
		return nil
	}
	return err
}

// rollbackPathConfig removes a config that a failed create had just added, logging any failure.
func (s *Server) rollbackPathConfig(ctx context.Context, name string) {
	if err := s.deletePathConfig(ctx, name); err != nil {
		logf("rolling back path config %s failed: %v", name, err)
	}
}

// pathConfigBody encodes the MediaMTX path config for ch; a channel without a source publishes to the path.
func pathConfigBody(ch store.Channel) (json.RawMessage, error) {
	source := ch.Source
	if source == "" {
		source = publisherSource
	}
	body, err := json.Marshal(pathConfig{Source: source, Record: ch.Record})
	if err != nil {
		return nil, fmt.Errorf("encoding path config: %w", err)
	}
	return body, nil
}
