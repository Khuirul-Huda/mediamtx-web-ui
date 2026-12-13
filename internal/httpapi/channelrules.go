package httpapi

import (
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

const (
	maxChannelNameLen        = 64
	maxChannelPathLen        = 128
	maxChannelDescriptionLen = 500
	publisherSource          = "publisher"
)

// channelPathPattern allows MediaMTX path names made of safe characters and / separators.
var channelPathPattern = regexp.MustCompile(`^[A-Za-z0-9_.~-]+(/[A-Za-z0-9_.~-]+)*$`)

// channelBody is the JSON body of POST /channels.
type channelBody struct {
	Name        string                     `json:"name"`
	Path        string                     `json:"path"`
	Source      string                     `json:"source"`
	Description string                     `json:"description"`
	Record      bool                       `json:"record"`
	Extra       map[string]json.RawMessage `json:"extra"`
}

// channelPatch is the JSON body of PATCH /channels/{id}; absent fields keep their value.
type channelPatch struct {
	Name        *string                    `json:"name"`
	Path        *string                    `json:"path"`
	Source      *string                    `json:"source"`
	Description *string                    `json:"description"`
	Record      *bool                      `json:"record"`
	Extra       map[string]json.RawMessage `json:"extra"` // nil when absent; {} clears the extras
}

// channel returns the channel described by the create body.
func (b channelBody) channel() store.Channel {
	return store.Channel{Name: b.Name, Path: b.Path, Source: b.Source, Description: b.Description, Record: b.Record}
}

// applyTo returns ch with every field present in the patch replaced.
func (p channelPatch) applyTo(ch store.Channel) store.Channel {
	if p.Name != nil {
		ch.Name = *p.Name
	}
	if p.Path != nil {
		ch.Path = *p.Path
	}
	if p.Source != nil {
		ch.Source = *p.Source
	}
	if p.Description != nil {
		ch.Description = *p.Description
	}
	if p.Record != nil {
		ch.Record = *p.Record
	}
	return ch
}

// withoutMaskedEcho drops a source that only echoes the masked form of the stored source,
// so that a client sending back what it read cannot overwrite the real credential.
func (p channelPatch) withoutMaskedEcho(stored string) channelPatch {
	masked := maskURLPassword(stored)
	if p.Source != nil && masked != stored && *p.Source == masked {
		p.Source = nil
	}
	return p
}

// normalizeChannel trims the name and source and derives whether mtx-ui manages the MediaMTX path.
func normalizeChannel(ch store.Channel) store.Channel {
	ch.Name = strings.TrimSpace(ch.Name)
	ch.Source = strings.TrimSpace(ch.Source)
	ch.Managed = ch.Source != "" || ch.Record
	return ch
}

// validateChannel returns a field-specific error for the first invalid field.
func validateChannel(ch store.Channel) error {
	if err := validateChannelName(ch.Name); err != nil {
		return err
	}
	if err := validateChannelPath(ch.Path); err != nil {
		return err
	}
	if err := validateChannelSource(ch.Source); err != nil {
		return err
	}
	return validateChannelDescription(ch.Description)
}

// validateChannelName checks the length of a trimmed name.
func validateChannelName(name string) error {
	length := utf8.RuneCountInString(name)
	if length < 1 || length > maxChannelNameLen {
		return errors.New("name must be 1 to 64 characters")
	}
	return nil
}

// validateChannelPath checks the MediaMTX path name: safe characters, bounded length, no parent segments.
func validateChannelPath(path string) error {
	if !channelPathPattern.MatchString(path) {
		return errors.New("path may only contain letters, digits and _.~- separated by /")
	}
	if len(path) > maxChannelPathLen {
		return errors.New("path must be at most 128 characters")
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == ".." {
			return errors.New("path must not contain .. segments")
		}
	}
	return nil
}

// validateChannelSource accepts no source, the publisher keyword, or a URL with a supported scheme.
func validateChannelSource(source string) error {
	if source == "" || source == publisherSource {
		return nil
	}
	u, err := url.Parse(source)
	if err != nil || u.Host == "" || !isSourceScheme(u.Scheme) {
		return errors.New("source must be empty, publisher, or a URL using rtsp, rtsps, rtmp, rtmps, http, https, srt, udp, whep or wheps")
	}
	return nil
}

// validateChannelDescription bounds the description length.
func validateChannelDescription(description string) error {
	if utf8.RuneCountInString(description) > maxChannelDescriptionLen {
		return errors.New("description must be at most 500 characters")
	}
	return nil
}

// isSourceScheme reports whether MediaMTX can pull from a source with this URL scheme.
func isSourceScheme(scheme string) bool {
	switch scheme {
	case "rtsp", "rtsps", "rtmp", "rtmps", "http", "https", "srt", "udp", "whep", "wheps":
		return true
	default:
		return false
	}
}
