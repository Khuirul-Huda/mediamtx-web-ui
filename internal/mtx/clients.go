package mtx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// ConnKind names a kind of client connection that MediaMTX can list and kick.
type ConnKind string

// The connection kinds that MediaMTX can list and kick.
const (
	KindRTSPSession   ConnKind = "rtsp-session"
	KindRTSPSSession  ConnKind = "rtsps-session"
	KindRTMPConn      ConnKind = "rtmp-conn"
	KindRTMPSConn     ConnKind = "rtmps-conn"
	KindSRTConn       ConnKind = "srt-conn"
	KindWebRTCSession ConnKind = "webrtc-session"
	KindHLSSession    ConnKind = "hls-session"
	KindMoQSession    ConnKind = "moq-session"
)

// Conn is a client connection normalised across protocols; fields a protocol lacks are zero.
type Conn struct {
	Kind          ConnKind
	ID            string
	Created       time.Time
	RemoteAddr    string
	State         string
	Path          string
	Query         string
	UserAgent     string
	InboundBytes  uint64
	OutboundBytes uint64
}

// connEndpoint maps a connection kind to its MediaMTX endpoints; base is e.g. "/v3/rtsp/sessions".
type connEndpoint struct {
	kind ConnKind
	base string
	list func(ctx context.Context, c *Client, ep connEndpoint) ([]Conn, error)
}

// connEndpoints is the fixed table of every kind that has a list and a kick endpoint.
var connEndpoints = []connEndpoint{
	{kind: KindRTSPSession, base: "/v3/rtsp/sessions", list: listConns[connWire]},
	{kind: KindRTSPSSession, base: "/v3/rtsps/sessions", list: listConns[connWire]},
	{kind: KindRTMPConn, base: "/v3/rtmp/conns", list: listConns[connWire]},
	{kind: KindRTMPSConn, base: "/v3/rtmps/conns", list: listConns[connWire]},
	{kind: KindSRTConn, base: "/v3/srt/conns", list: listConns[srtConnWire]},
	{kind: KindWebRTCSession, base: "/v3/webrtc/sessions", list: listConns[connWire]},
	{kind: KindHLSSession, base: "/v3/hls/sessions", list: listConns[connWire]},
	{kind: KindMoQSession, base: "/v3/moq/sessions", list: listConns[connWire]},
}

// connRecord is a decoded MediaMTX connection that can be normalised into a Conn.
type connRecord interface {
	conn(kind ConnKind) Conn
}

// connWire holds the fields shared by RTSP, RTMP, WebRTC, HLS and MoQ entries.
type connWire struct {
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

// conn normalises a connWire.
func (w connWire) conn(kind ConnKind) Conn {
	return Conn{
		Kind:          kind,
		ID:            w.ID,
		Created:       w.Created,
		RemoteAddr:    w.RemoteAddr,
		State:         w.State,
		Path:          w.Path,
		Query:         w.Query,
		UserAgent:     w.UserAgent,
		InboundBytes:  w.InboundBytes,
		OutboundBytes: w.OutboundBytes,
	}
}

// srtConnWire is an SRT connection, which reports bytes as bytesReceived and bytesSent.
type srtConnWire struct {
	connWire
	BytesReceived uint64 `json:"bytesReceived"`
	BytesSent     uint64 `json:"bytesSent"`
}

// conn normalises an srtConnWire, taking the SRT byte counters.
func (w srtConnWire) conn(kind ConnKind) Conn {
	conn := w.connWire.conn(kind)
	conn.InboundBytes = w.BytesReceived
	conn.OutboundBytes = w.BytesSent
	return conn
}

// listConns lists one kind's connections and normalises them.
func listConns[W connRecord](ctx context.Context, c *Client, ep connEndpoint) ([]Conn, error) {
	wires, err := listAll[W](ctx, c, c.api(ep.base+"/list"))
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", ep.kind, err)
	}
	conns := make([]Conn, 0, len(wires))
	for _, wire := range wires {
		conns = append(conns, wire.conn(ep.kind))
	}
	return conns, nil
}

// Clients lists the connections of every protocol that MediaMTX has enabled.
func (c *Client) Clients(ctx context.Context) ([]Conn, error) {
	var all []Conn
	for _, ep := range connEndpoints {
		conns, err := ep.list(ctx, c, ep)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("listing clients: %w", err)
		}
		all = append(all, conns...)
	}
	return all, nil
}

// Kick disconnects one connection of the given kind.
func (c *Client) Kick(ctx context.Context, kind ConnKind, id string) error {
	ep, ok := findConnEndpoint(kind)
	if !ok {
		return fmt.Errorf("kicking %q: %w", kind, ErrUnknownKind)
	}
	target := c.api(ep.base + "/kick/" + url.PathEscape(id))
	if err := c.call(ctx, request{method: http.MethodPost, target: target}, nil); err != nil {
		return fmt.Errorf("kicking %s %s: %w", kind, id, err)
	}
	return nil
}

// findConnEndpoint returns the table entry for kind.
func findConnEndpoint(kind ConnKind) (connEndpoint, bool) {
	for _, ep := range connEndpoints {
		if ep.kind == kind {
			return ep, true
		}
	}
	return connEndpoint{}, false
}
