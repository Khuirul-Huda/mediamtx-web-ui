package httpapi

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// ReapplyReport counts what ReapplyConfig wrote to MediaMTX.
type ReapplyReport struct {
	GlobalKeys      int
	PathDefaultKeys int
	PathsAdded      int
	PathsPatched    int
	MonitorKeys     int
}

// Changed reports whether the run wrote anything.
func (r ReapplyReport) Changed() bool {
	return r != ReapplyReport{}
}

// ReapplyConfig writes back what mtx-ui changed and MediaMTX has since lost, such as after a restart.
// It sends only the values that differ, so a setting that already holds its value is not touched.
func (s *Server) ReapplyConfig(ctx context.Context) (ReapplyReport, error) {
	var report ReapplyReport
	var err error
	if report.GlobalKeys, err = s.reapplyTarget(ctx, s.globalTarget()); err != nil {
		return report, err
	}
	if report.PathDefaultKeys, err = s.reapplyTarget(ctx, s.pathDefaultsTarget()); err != nil {
		return report, err
	}
	if report.PathsAdded, report.PathsPatched, err = s.reapplyChannels(ctx); err != nil {
		return report, err
	}
	if report.MonitorKeys, err = s.reapplyMonitoring(ctx); err != nil {
		return report, err
	}
	return report, nil
}

// reapplyTarget sends, in one PATCH, the overlay values of a config object that MediaMTX does not hold.
func (s *Server) reapplyTarget(ctx context.Context, t configTarget) (int, error) {
	entries, err := s.cfg.Store.OverlayEntries(ctx, t.scope, "")
	if err != nil {
		return 0, wrapStoreError(err)
	}
	if len(entries) == 0 {
		return 0, nil
	}
	live, err := t.read(ctx)
	if err != nil {
		return 0, err
	}
	liveFields, err := decodeObject(live)
	if err != nil {
		return 0, err
	}
	desired := make(map[string]json.RawMessage, len(entries))
	for _, e := range entries {
		desired[e.Key] = e.Value
	}
	changed := changedKeys(liveFields, desired)
	if len(changed) == 0 {
		return 0, nil
	}
	body, err := encodeObject(changed)
	if err != nil {
		return 0, err
	}
	if err := t.patch(ctx, body); err != nil {
		return 0, err
	}
	if err := s.afterConfigWrite(ctx, t); err != nil {
		return 0, err
	}
	return len(changed), nil
}

// reapplyChannels restores the path config of every managed channel that MediaMTX lacks, and sends the
// settings of the others that differ. It returns how many paths it added and how many it patched.
func (s *Server) reapplyChannels(ctx context.Context) (int, int, error) {
	channels, err := s.cfg.Store.ListChannels(ctx)
	if err != nil {
		return 0, 0, wrapStoreError(err)
	}
	added, patched := 0, 0
	for _, ch := range channels {
		if !ch.Managed {
			continue
		}
		wasAdded, wasPatched, err := s.reapplyChannel(ctx, ch)
		if err != nil {
			return added, patched, err
		}
		added, patched = added+boolCount(wasAdded), patched+boolCount(wasPatched)
	}
	return added, patched, nil
}

// reapplyChannel adds or patches the path config of one managed channel.
func (s *Server) reapplyChannel(ctx context.Context, ch store.Channel) (bool, bool, error) {
	extras, err := s.loadExtras(ctx, ch.Path)
	if err != nil {
		return false, false, err
	}
	patched, err := s.patchChannelConfig(ctx, ch, extras)
	if errors.Is(err, mtx.ErrNotFound) {
		return true, false, s.addChannelConfig(ctx, ch, extras)
	}
	return false, patched, err
}

// boolCount turns a flag into 1 or 0 for a count.
func boolCount(flag bool) int {
	if flag {
		return 1
	}
	return 0
}
