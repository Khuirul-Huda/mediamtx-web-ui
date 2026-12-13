package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// pathTakenError refuses a managed channel whose path MediaMTX already configures: mtx-ui must not own it.
type pathTakenError struct{ path string }

// Error names the path and says why it is refused.
func (e pathTakenError) Error() string {
	return fmt.Sprintf("MediaMTX already has a path named %q; mtx-ui only manages paths it creates", e.path)
}

// channelChange is one update of a channel and the extra settings on either side of it.
type channelChange struct {
	old, next   store.Channel
	storedExtra extraSettings
	nextExtra   extraSettings
	defaults    map[string]json.RawMessage
}

// ensurePathFree returns pathTakenError when MediaMTX already has a config for name.
func (s *Server) ensurePathFree(ctx context.Context, name string) error {
	_, err := s.cfg.MTX.PathConfig(ctx, name)
	switch {
	case err == nil:
		return pathTakenError{path: name}
	case errors.Is(err, mtx.ErrNotFound):
		return nil
	default:
		return err
	}
}

// addChannelConfig adds the managed config of ch, refusing a path that MediaMTX already has.
func (s *Server) addChannelConfig(ctx context.Context, ch store.Channel, extras extraSettings) error {
	if err := s.ensurePathFree(ctx, ch.Path); err != nil {
		return err
	}
	body, err := s.pathConfigFor(ctx, ch, extras)
	if err != nil {
		return err
	}
	return s.cfg.MTX.AddPathConfig(ctx, ch.Path, body)
}

// patchChannelConfig sends MediaMTX only the settings of ch that differ from its live config, and
// reports whether it sent any. It returns mtx.ErrNotFound when MediaMTX has no config for the path.
func (s *Server) patchChannelConfig(ctx context.Context, ch store.Channel, extras extraSettings) (bool, error) {
	live, err := s.cfg.MTX.PathConfig(ctx, ch.Path)
	if err != nil {
		return false, err
	}
	liveFields, err := decodeObject(live)
	if err != nil {
		return false, err
	}
	desired, err := pathSettings(ch, extras)
	if err != nil {
		return false, err
	}
	changed := changedKeys(liveFields, desired)
	if len(changed) == 0 {
		return false, nil
	}
	body, err := encodeObject(changed)
	if err != nil {
		return false, err
	}
	if err := s.cfg.MTX.PatchPathConfig(ctx, ch.Path, body); err != nil {
		return false, err
	}
	return true, nil
}

// syncChannelConfig makes the MediaMTX config follow an updated channel.
func (s *Server) syncChannelConfig(ctx context.Context, c channelChange) error {
	if !c.next.Managed {
		if err := s.releaseChannelConfig(ctx, c.old); err != nil {
			return err
		}
		if c.old.Monitored {
			return wrapStoreError(s.cfg.Store.SetChannelMonitored(ctx, c.next.ID, false))
		}
		return nil
	}
	if !c.old.Managed || c.old.Path != c.next.Path {
		if err := s.addChannelConfig(ctx, c.next, c.nextExtra); err != nil {
			return err
		}
		return s.releaseChannelConfig(ctx, c.old)
	}
	extras := restoredDefaults(c.storedExtra, c.nextExtra, c.defaults)
	_, err := s.patchChannelConfig(ctx, c.next, extras)
	if errors.Is(err, mtx.ErrNotFound) {
		return s.addChannelConfig(ctx, c.next, c.nextExtra)
	}
	return err
}

// releaseChannelConfig removes the config of a channel that was managed, and the extras stored for it.
// A channel that was never managed owns nothing in MediaMTX, so nothing is removed.
func (s *Server) releaseChannelConfig(ctx context.Context, old store.Channel) error {
	if !old.Managed {
		return nil
	}
	if err := s.deletePathConfig(ctx, old.Path); err != nil {
		return err
	}
	if err := s.cfg.Store.DeleteOverlayPath(ctx, old.Path); err != nil {
		return wrapStoreError(err)
	}
	return nil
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

// pathConfigFor returns the add body of ch: its settings, and the monitoring hooks when the channel is monitored.
func (s *Server) pathConfigFor(ctx context.Context, ch store.Channel, extras extraSettings) (json.RawMessage, error) {
	if !ch.Monitored {
		return pathConfigBody(ch, extras)
	}
	settings, err := pathSettings(ch, extras)
	if err != nil {
		return nil, err
	}
	hooks, err := s.channelHookCommands(ctx, ch.Path)
	if err != nil {
		return nil, err
	}
	for key, command := range hooks {
		settings[key] = encodeScalar(command)
	}
	return encodeObject(settings)
}
