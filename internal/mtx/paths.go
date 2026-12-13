package mtx

import (
	"context"
	"fmt"
	"time"
)

// Path is the runtime state of one MediaMTX path.
type Path struct {
	Name          string      `json:"name"`
	ConfName      string      `json:"confName"`
	Source        *PathSource `json:"source"`
	Available     bool        `json:"available"`
	Online        bool        `json:"online"`
	OnlineTime    *time.Time  `json:"onlineTime"`
	Recording     bool        `json:"recording"`
	Tracks        []PathTrack `json:"tracks2"`
	ReaderCount   int         `json:"readerCount"`
	InboundBytes  uint64      `json:"inboundBytes"`
	OutboundBytes uint64      `json:"outboundBytes"`
}

// PathSource identifies what feeds a path.
type PathSource struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// PathTrack is one media track of a path.
type PathTrack struct {
	Codec string `json:"codec"`
}

// Paths returns the runtime state of every path, across all pages.
func (c *Client) Paths(ctx context.Context) ([]Path, error) {
	paths, err := listAll[Path](ctx, c, c.api("/v3/paths/list"))
	if err != nil {
		return nil, fmt.Errorf("listing paths: %w", err)
	}
	return paths, nil
}

// Path returns the runtime state of the named path.
func (c *Client) Path(ctx context.Context, name string) (Path, error) {
	var p Path
	if err := c.get(ctx, c.api("/v3/paths/get/"+escapePath(name)), &p); err != nil {
		return Path{}, fmt.Errorf("getting path %s: %w", name, err)
	}
	return p, nil
}
