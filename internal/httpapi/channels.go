package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// channelConflictMessage answers a create or update that clashes with another channel.
const channelConflictMessage = "a channel with this name or path exists"

// channelNotFoundMessage answers a request for a channel id that does not exist.
const channelNotFoundMessage = "channel not found"

// channelView is one channel in the API.
type channelView struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	Path        string         `json:"path"`
	Source      string         `json:"source"`
	Description string         `json:"description"`
	Record      bool           `json:"record"`
	Managed     bool           `json:"managed"`
	Monitored   bool           `json:"monitored"`
	Extra       map[string]any `json:"extra"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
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
// The extra settings are added by channelView, because they live in the overlay.
func newChannelView(ch store.Channel) channelView {
	return channelView{
		ID:          ch.ID,
		Name:        ch.Name,
		Path:        ch.Path,
		Source:      maskURLPassword(ch.Source),
		Description: ch.Description,
		Record:      ch.Record,
		Managed:     ch.Managed,
		Monitored:   ch.Monitored,
		Extra:       map[string]any{},
		CreatedAt:   ch.CreatedAt.UTC(),
		UpdatedAt:   ch.UpdatedAt.UTC(),
	}
}

// channelView converts a stored channel and its extra settings, with secrets masked, into its API form.
func (s *Server) channelView(ctx context.Context, ch store.Channel) (channelView, error) {
	view := newChannelView(ch)
	if !ch.Managed {
		return view, nil
	}
	extras, err := s.loadExtras(ctx, ch.Path)
	if err != nil {
		return channelView{}, err
	}
	view.Extra, err = extraView(extras)
	if err != nil {
		return channelView{}, err
	}
	return view, nil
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
		view, err := s.channelView(r.Context(), ch)
		if err != nil {
			writeFailure(w, err)
			return
		}
		views = append(views, view)
	}
	writeJSON(w, http.StatusOK, channelList{Items: views})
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

// auditChannel records a successful change to ch under action.
func (s *Server) auditChannel(r *http.Request, action string, ch store.Channel) {
	detail := channelAuditDetail{Name: ch.Name, Source: auditSource(ch.Source), Record: ch.Record}
	s.audit(r, auditEvent{Action: action, Target: ch.Path, Outcome: "ok", Detail: detail})
}

// auditExtras records the names of the extra settings a channel holds after a change; never their values,
// because a command can carry a secret.
func (s *Server) auditExtras(r *http.Request, path string, extras extraSettings) {
	if len(extras) == 0 {
		return
	}
	s.audit(r, auditEvent{Action: "channel.extra", Target: path, Outcome: "ok", Detail: sortedKeys(extras)})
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
