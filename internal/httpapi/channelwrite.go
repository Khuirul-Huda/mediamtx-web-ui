package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// handleChannelCreate answers POST /channels, adding the MediaMTX config of a managed channel first.
func (s *Server) handleChannelCreate(w http.ResponseWriter, r *http.Request) {
	var body channelBody
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ch := normalizeChannel(body.channel())
	if err := validateChannel(ch); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	extras := extraSettings(body.Extra)
	if _, err := s.checkWrite(r, extraCheck{channel: ch, next: extras}); err != nil {
		writeExtraError(w, err)
		return
	}
	created, err := s.createChannel(r.Context(), ch, extras)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	view, err := s.channelView(r.Context(), created)
	if err != nil {
		writeFailure(w, err)
		return
	}
	s.auditChannel(r, "channel.create", created)
	s.auditExtras(r, created.Path, extras)
	writeJSON(w, http.StatusCreated, view)
}

// handleChannelUpdate answers PATCH /channels/{id} and brings the MediaMTX config in line.
func (s *Server) handleChannelUpdate(w http.ResponseWriter, r *http.Request) {
	old, err := s.channelFromRequest(r)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	var patch channelPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	next := normalizeChannel(patch.withoutMaskedEcho(old.Source).applyTo(old))
	if err := validateChannel(next); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.applyChannelUpdate(w, r, channelUpdate{old: old, next: next, patchExtra: patch.Extra})
}

// channelUpdate is a validated PATCH of a channel and the extras on either side of it.
type channelUpdate struct {
	old, next  store.Channel
	patchExtra map[string]json.RawMessage // nil when the body did not send extras
	stored     extraSettings
	nextExtra  extraSettings
	defaults   map[string]json.RawMessage
	updated    store.Channel
}

// applyChannelUpdate checks, stores and syncs one channel update.
func (s *Server) applyChannelUpdate(w http.ResponseWriter, r *http.Request, u channelUpdate) {
	ctx := r.Context()
	stored, err := s.storedExtras(ctx, u.old)
	if err != nil {
		writeFailure(w, err)
		return
	}
	u.stored = stored
	u.nextExtra = s.nextExtras(u, stored)
	if err := checkMonitoredExtras(u.next, u.nextExtra); err != nil {
		writeMonitorError(w, err)
		return
	}
	u.defaults, err = s.checkWrite(r, extraCheck{channel: u.next, stored: stored, next: u.nextExtra})
	if err != nil {
		writeExtraError(w, err)
		return
	}
	if err := s.checkPathAvailable(ctx, u.old, u.next); err != nil {
		writeChannelError(w, err)
		return
	}
	u.updated, err = s.cfg.Store.UpdateChannel(ctx, u.next)
	if err != nil {
		writeChannelError(w, wrapStoreError(err))
		return
	}
	change := channelChange{old: u.old, next: u.updated, storedExtra: stored, nextExtra: u.nextExtra, defaults: u.defaults}
	if err := s.syncChannelConfig(ctx, change); err != nil {
		writeChannelError(w, err)
		return
	}
	if !u.updated.Managed {
		u.updated.Monitored = false
	}
	s.finishChannelUpdate(w, r, u)
}

// storedExtras returns the extras stored for a managed channel, and none for any other.
func (s *Server) storedExtras(ctx context.Context, ch store.Channel) (extraSettings, error) {
	if !ch.Managed {
		return nil, nil
	}
	return s.loadExtras(ctx, ch.Path)
}

// nextExtras returns the extras a channel update leaves in place: the body's extras when it sent any,
// the stored ones otherwise, and none once the channel is no longer managed.
func (s *Server) nextExtras(u channelUpdate, stored extraSettings) extraSettings {
	if u.patchExtra != nil {
		return extraSettings(u.patchExtra)
	}
	if !u.next.Managed {
		return nil
	}
	return stored
}

// checkPathAvailable refuses a channel that becomes managed on, or moves to, a path MediaMTX already has.
func (s *Server) checkPathAvailable(ctx context.Context, old, next store.Channel) error {
	if !next.Managed || (old.Managed && old.Path == next.Path) {
		return nil
	}
	return s.ensurePathFree(ctx, next.Path)
}

// finishChannelUpdate stores the extras of an updated channel, audits the change and answers 200.
func (s *Server) finishChannelUpdate(w http.ResponseWriter, r *http.Request, u channelUpdate) {
	updated := u.updated
	if updated.Managed {
		if err := s.saveExtras(r.Context(), updated.Path, u.nextExtra); err != nil {
			writeFailure(w, err)
			return
		}
	}
	view, err := s.channelView(r.Context(), updated)
	if err != nil {
		writeFailure(w, err)
		return
	}
	s.auditChannel(r, "channel.update", updated)
	if u.patchExtra != nil {
		s.auditExtras(r, updated.Path, u.nextExtra)
	}
	writeJSON(w, http.StatusOK, view)
}

// handleChannelDelete answers DELETE /channels/{id}, removing a managed channel's MediaMTX config too.
func (s *Server) handleChannelDelete(w http.ResponseWriter, r *http.Request) {
	ch, err := s.channelFromRequest(r)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	if err := s.releaseChannelConfig(r.Context(), ch); err != nil {
		writeFailure(w, err)
		return
	}
	if err := s.cfg.Store.DeleteChannel(r.Context(), ch.ID); err != nil {
		writeChannelError(w, wrapStoreError(err))
		return
	}
	s.auditChannel(r, "channel.delete", ch)
	w.WriteHeader(http.StatusNoContent)
}

// checkWrite validates the extras of a channel write. It fetches the path defaults only when extras are involved,
// and returns them for the MediaMTX sync that follows.
func (s *Server) checkWrite(r *http.Request, c extraCheck) (map[string]json.RawMessage, error) {
	if len(c.stored) == 0 && len(c.next) == 0 {
		return nil, nil
	}
	raw, err := s.cfg.MTX.PathDefaults(r.Context())
	if err != nil {
		return nil, err
	}
	defaults, err := decodeObject(raw)
	if err != nil {
		return nil, err
	}
	c.defaults = defaults
	return defaults, checkExtras(r, c)
}

// createChannel adds the managed config first, stores the channel and extras, and undoes both if storing fails.
func (s *Server) createChannel(ctx context.Context, ch store.Channel, extras extraSettings) (store.Channel, error) {
	if ch.Managed {
		if err := s.addChannelConfig(ctx, ch, extras); err != nil {
			return store.Channel{}, err
		}
	}
	created, err := s.cfg.Store.CreateChannel(ctx, ch)
	if err != nil {
		s.rollbackManaged(ctx, ch)
		return store.Channel{}, wrapStoreError(err)
	}
	if !created.Managed {
		return created, nil
	}
	if err := s.saveExtras(ctx, created.Path, extras); err != nil {
		s.rollbackManaged(ctx, created)
		_ = s.cfg.Store.DeleteChannel(ctx, created.ID)
		return store.Channel{}, err
	}
	return created, nil
}

// rollbackManaged removes the MediaMTX config of a managed channel that a failed create had added.
func (s *Server) rollbackManaged(ctx context.Context, ch store.Channel) {
	if !ch.Managed {
		return
	}
	s.rollbackPathConfig(ctx, ch.Path)
	if err := s.cfg.Store.DeleteOverlayPath(ctx, ch.Path); err != nil {
		logf("rolling back extras of %s failed: %v", ch.Path, err)
	}
}

// writeExtraError answers a refused extra setting: 400 for a bad value, 403 for a role below admin.
func writeExtraError(w http.ResponseWriter, err error) {
	var invalid invalidSettingError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.message)
	case errors.Is(err, errRunOnNeedsAdmin):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeChannelError(w, err)
	}
}

// writeChannelError maps store conflicts, misses and MediaMTX path clashes to their HTTP answers.
func writeChannelError(w http.ResponseWriter, err error) {
	var taken pathTakenError
	switch {
	case errors.As(err, &taken):
		writeError(w, http.StatusConflict, taken.Error())
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, channelConflictMessage)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, channelNotFoundMessage)
	default:
		writeFailure(w, err)
	}
}
