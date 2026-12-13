package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// clientList is the body of GET /clients.
type clientList struct {
	Items []clientView `json:"items"`
}

// clientView is one client connection, whatever protocol it uses.
type clientView struct {
	Kind          string    `json:"kind"`
	ID            string    `json:"id"`
	Created       time.Time `json:"created"`
	RemoteAddr    string    `json:"remoteAddr"`
	State         string    `json:"state"`
	Path          string    `json:"path"`
	Query         string    `json:"query"`
	UserAgent     string    `json:"userAgent"`
	InboundBytes  uint64    `json:"inboundBytes"`
	OutboundBytes uint64    `json:"outboundBytes"`
}

// handleClients answers GET /clients with every connection MediaMTX lists.
func (s *Server) handleClients(w http.ResponseWriter, r *http.Request) {
	conns, err := s.cfg.MTX.Clients(r.Context())
	if err != nil {
		writeFailure(w, err)
		return
	}
	items := make([]clientView, 0, len(conns))
	for _, conn := range conns {
		items = append(items, newClientView(conn))
	}
	writeJSON(w, http.StatusOK, clientList{Items: items})
}

// handleKick answers POST /clients/{kind}/{id}/kick by ending one connection.
func (s *Server) handleKick(w http.ResponseWriter, r *http.Request) {
	kind := mtx.ConnKind(r.PathValue("kind"))
	id := r.PathValue("id")
	err := s.cfg.MTX.Kick(r.Context(), kind, id)
	if errors.Is(err, mtx.ErrUnknownKind) {
		writeError(w, http.StatusBadRequest, "unknown connection kind")
		return
	}
	if err != nil {
		writeMTXError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "client.kick", Target: string(kind) + "/" + id, Outcome: "ok"})
	w.WriteHeader(http.StatusNoContent)
}

// newClientView converts a MediaMTX connection into its API form.
func newClientView(conn mtx.Conn) clientView {
	return clientView{
		Kind:          string(conn.Kind),
		ID:            conn.ID,
		Created:       conn.Created.UTC(),
		RemoteAddr:    conn.RemoteAddr,
		State:         conn.State,
		Path:          conn.Path,
		Query:         conn.Query,
		UserAgent:     conn.UserAgent,
		InboundBytes:  conn.InboundBytes,
		OutboundBytes: conn.OutboundBytes,
	}
}
