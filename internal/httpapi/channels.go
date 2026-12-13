package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// channelConflictMessage answers a create or update that clashes with another channel.
const channelConflictMessage = "a channel with this name or path exists"

// channelNotFoundMessage answers a request for a channel id that does not exist.
const channelNotFoundMessage = "channel not found"

// channelView is one channel in the API.
type channelView struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	Record      bool      `json:"record"`
	Managed     bool      `json:"managed"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// channelList is the body of GET /channels.
type channelList struct {
	Items []channelView `json:"items"`
}

// channelAuditDetail is what the audit log records about a channel; it never holds URL credentials.
type channelAuditDetail struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Record bool   `json:"record"`
}

// newChannelView converts a stored channel into its API form, with any URL password masked.
func newChannelView(ch store.Channel) channelView {
	return channelView{
		ID:          ch.ID,
		Name:        ch.Name,
		Path:        ch.Path,
		Source:      maskURLPassword(ch.Source),
		Description: ch.Description,
		Record:      ch.Record,
		Managed:     ch.Managed,
		CreatedAt:   ch.CreatedAt.UTC(),
		UpdatedAt:   ch.UpdatedAt.UTC(),
	}
}

// handleChannels answers GET /channels.
func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := s.cfg.Store.ListChannels(r.Context())
	if err != nil {
		writeStoreError(w, wrapStoreError(err))
		return
	}
	views := make([]channelView, 0, len(channels))
	for _, ch := range channels {
		views = append(views, newChannelView(ch))
	}
	writeJSON(w, http.StatusOK, channelList{Items: views})
}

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
	created, err := s.createChannel(r.Context(), ch)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	s.auditChannel(r, "channel.create", created)
	writeJSON(w, http.StatusCreated, newChannelView(created))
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
	updated, err := s.cfg.Store.UpdateChannel(r.Context(), next)
	if err != nil {
		writeChannelError(w, wrapStoreError(err))
		return
	}
	if err := s.syncChannelConfig(r.Context(), old, updated); err != nil {
		writeMTXError(w, err)
		return
	}
	s.auditChannel(r, "channel.update", updated)
	writeJSON(w, http.StatusOK, newChannelView(updated))
}

// handleChannelDelete answers DELETE /channels/{id}, removing a managed channel's MediaMTX config too.
func (s *Server) handleChannelDelete(w http.ResponseWriter, r *http.Request) {
	ch, err := s.channelFromRequest(r)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	if ch.Managed {
		if err := s.deletePathConfig(r.Context(), ch.Path); err != nil {
			writeMTXError(w, err)
			return
		}
	}
	if err := s.cfg.Store.DeleteChannel(r.Context(), ch.ID); err != nil {
		writeChannelError(w, wrapStoreError(err))
		return
	}
	s.auditChannel(r, "channel.delete", ch)
	w.WriteHeader(http.StatusNoContent)
}

// channelFromRequest loads the channel named by the {id} path value.
func (s *Server) channelFromRequest(r *http.Request) (store.Channel, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return store.Channel{}, wrapStoreError(store.ErrNotFound)
	}
	ch, err := s.cfg.Store.ChannelByID(r.Context(), id)
	if err != nil {
		return store.Channel{}, wrapStoreError(err)
	}
	return ch, nil
}

// createChannel adds the managed config first, stores the channel and undoes the config if storing fails.
func (s *Server) createChannel(ctx context.Context, ch store.Channel) (store.Channel, error) {
	added := false
	if ch.Managed {
		var err error
		if added, err = s.ensurePathConfig(ctx, ch); err != nil {
			return store.Channel{}, err
		}
	}
	created, err := s.cfg.Store.CreateChannel(ctx, ch)
	if err != nil {
		if added {
			s.rollbackPathConfig(ctx, ch.Path)
		}
		return store.Channel{}, wrapStoreError(err)
	}
	return created, nil
}

// writeChannelError answers an error from a channel handler, mapping store conflicts and misses.
func writeChannelError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, channelConflictMessage)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, channelNotFoundMessage)
	default:
		writeFailure(w, err)
	}
}

// auditChannel records a successful change to ch under action.
func (s *Server) auditChannel(r *http.Request, action string, ch store.Channel) {
	detail := channelAuditDetail{Name: ch.Name, Source: auditSource(ch.Source), Record: ch.Record}
	s.audit(r, auditEvent{Action: action, Target: ch.Path, Outcome: "ok", Detail: detail})
}

// auditSource returns the host of a source URL without userinfo, path or query, or the keyword as is.
func auditSource(source string) string {
	u, err := url.Parse(source)
	if err != nil {
		return ""
	}
	if u.Host == "" {
		return source
	}
	return u.Host
}
