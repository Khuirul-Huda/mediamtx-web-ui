package httpapi

import (
	"context"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// reapplyMonitoring restores the monitoring hooks that MediaMTX lost: those of every monitored channel and the
// connection hooks when the switch is on. It writes only empty keys, so a command of someone else is never replaced.
func (s *Server) reapplyMonitoring(ctx context.Context) (int, error) {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	mode, err := s.storedMode(ctx)
	if isStoreNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	setup, err := s.monitorSetupFor(ctx, mode)
	if err != nil {
		return 0, err
	}
	channels, err := s.cfg.Store.ListChannels(ctx)
	if err != nil {
		return 0, wrapStoreError(err)
	}
	restored := 0
	for _, ch := range channels {
		if !ch.Monitored || !ch.Managed {
			continue
		}
		n, err := s.reapplyChannelHooks(ctx, setup, ch)
		if err != nil {
			return restored, err
		}
		restored += n
	}
	n, err := s.reapplyConnectionHooks(ctx, setup)
	return restored + n, err
}

// reapplyChannelHooks writes the empty hook keys of one monitored channel path. A missing path is left to reapplyChannels.
func (s *Server) reapplyChannelHooks(ctx context.Context, setup monitor.Setup, ch store.Channel) (int, error) {
	live, err := s.livePathFields(ctx, ch.Path)
	if isNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	pending := pendingHooks(live, monitor.ChannelHooks(setup, ch.Path))
	if err := s.patchPath(ctx, ch.Path, pending); err != nil {
		return 0, err
	}
	return len(pending), nil
}

// reapplyConnectionHooks writes the empty global connection keys when the connections switch is on.
func (s *Server) reapplyConnectionHooks(ctx context.Context, setup monitor.Setup) (int, error) {
	on, err := s.connectionsOn(ctx, "")
	if err != nil || !on {
		return 0, err
	}
	live, err := s.globalFields(ctx)
	if err != nil {
		return 0, err
	}
	pending := pendingHooks(live, monitor.ConnectionHooks(setup))
	if err := s.patchGlobal(ctx, pending); err != nil {
		return 0, err
	}
	return len(pending), nil
}
