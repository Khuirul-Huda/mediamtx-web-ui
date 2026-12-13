package monitor

import (
	"errors"
	"net/url"
	"strings"
)

// Mode says how a hook carries its details. Basic sends only the token; extended also imports the
// MediaMTX variables of the event with curl's --variable, which needs curl 8.3 or later.
type Mode string

// The two hook modes.
const (
	ModeBasic    Mode = "basic"
	ModeExtended Mode = "extended"
)

// Setup is what every hook command depends on: the mode, the base URL of the callback listener and the key.
type Setup struct {
	Mode     Mode
	HookBase string
	Key      []byte
}

// hookTimeoutSeconds bounds one hook request, so a stuck listener cannot hold MediaMTX.
const hookTimeoutSeconds = "5"

// hookPathPrefix is the route of every monitoring hook on the callback listener.
const hookPathPrefix = "/api/v1/mtx/hook/"

// Command returns the curl command MediaMTX runs for kind on path. The command has no shell syntax and
// no dollar sign, so MediaMTX passes it through as plain words.
func Command(setup Setup, kind Kind, path string) string {
	words := []string{
		"curl", "-fsS", "-m", hookTimeoutSeconds, "-X", "POST",
		"-H", HeaderName + ":" + Token(setup.Key, path),
	}
	if setup.Mode == ModeExtended {
		words = append(words, extendedWords(kind)...)
	}
	words = append(words, hookURL(setup.HookBase, kind, path))
	return strings.Join(words, " ")
}

// extendedWords imports the variables of kind and posts them as a JSON body.
func extendedWords(kind Kind) []string {
	variables := variablesOf(kind)
	words := make([]string, 0, 2*len(variables)+4)
	fields := make([]string, 0, len(variables))
	for _, v := range variables {
		words = append(words, "--variable", "%"+v)
		fields = append(fields, `"`+fieldOf(v)+`":"{{`+v+`:json}}"`)
	}
	body := "{" + strings.Join(fields, ",") + "}"
	words = append(words, "--expand-data", "'"+body+"'", "-H", "Content-Type:application/json")
	return words
}

// hookURL returns the callback URL for kind on path, with the path percent-encoded.
func hookURL(base string, kind Kind, path string) string {
	return base + hookPathPrefix + string(kind) + "?path=" + url.QueryEscape(path)
}

// ChannelHooks returns the runOn keys that monitoring sets on a channel path, each with its command.
func ChannelHooks(setup Setup, path string) map[string]string {
	return hooksFor(setup, path, channelKinds())
}

// ConnectionHooks returns the server-wide runOnConnect and runOnDisconnect commands.
func ConnectionHooks(setup Setup) map[string]string {
	return hooksFor(setup, "", connectionKinds())
}

// hooksFor maps the key of each kind to its command on path.
func hooksFor(setup Setup, path string, kinds []Kind) map[string]string {
	out := make(map[string]string, len(kinds))
	for _, kind := range kinds {
		out[KeyOf(kind)] = Command(setup, kind, path)
	}
	return out
}

// ChannelHookKeys returns the runOn keys that monitoring uses on a channel path.
func ChannelHookKeys() []string {
	return keysOf(channelKinds())
}

// ConnectionHookKeys returns the server-wide keys that the connections switch uses.
func ConnectionHookKeys() []string {
	return keysOf(connectionKinds())
}

// keysOf returns the MediaMTX keys of kinds.
func keysOf(kinds []Kind) []string {
	keys := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		keys = append(keys, KeyOf(kind))
	}
	return keys
}

// IsChannelHookKey reports whether key is a runOn key that monitoring uses on a channel path.
func IsChannelHookKey(key string) bool {
	for _, k := range ChannelHookKeys() {
		if k == key {
			return true
		}
	}
	return false
}

// ValidateHookBase checks the base URL the hooks post to. It must be an http or https URL with a host and
// no path, query or characters that MediaMTX would split, quote or expand.
func ValidateHookBase(base string) error {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errBadHookBase
	}
	if u.Path != "" || u.RawQuery != "" || strings.ContainsAny(base, hookBaseForbidden) {
		return errBadHookBase
	}
	return nil
}

// hookBaseForbidden lists characters that a hook base must not contain.
const hookBaseForbidden = " \t\"'$;|&`\\?#%"

// errBadHookBase is the refusal of a hook base URL.
var errBadHookBase = errors.New("the hook base URL must be http:// or https:// followed by host and port, with no path, query or spaces")
