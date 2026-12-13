package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// envLookup reads one environment variable; os.LookupEnv has this shape.
type envLookup func(key string) (string, bool)

// Built-in defaults, used when neither the flag nor the environment variable is given.
const (
	defaultListen         = "127.0.0.1:8080"
	defaultCallbackListen = "127.0.0.1:9180"
	defaultDataDir        = "./mtx-ui-data"
	defaultMTXAPI         = "http://127.0.0.1:9997"
	defaultMTXPlayback    = "http://127.0.0.1:9996"
	defaultMTXWebRTC      = "http://127.0.0.1:8889"
	defaultMTXMetrics     = "http://127.0.0.1:9998"
	authOn                = "on"
	authOff               = "off"
)

// Environment variables that supply a flag's default. Flags given on the command line win.
const (
	envListen           = "MTXUI_LISTEN"
	envCallbackListen   = "MTXUI_CALLBACK_LISTEN"
	envHookBaseURL      = "MTXUI_HOOK_BASE_URL"
	envDataDir          = "MTXUI_DATA"
	envMTXAPI           = "MTXUI_MTX_API"
	envMTXPlayback      = "MTXUI_MTX_PLAYBACK"
	envMTXWebRTC        = "MTXUI_MTX_WEBRTC"
	envMTXMetrics       = "MTXUI_MTX_METRICS"
	envMTXUser          = "MTXUI_MTX_USER"
	envMTXPass          = "MTXUI_MTX_PASS"
	envTLSCert          = "MTXUI_TLS_CERT"
	envTLSKey           = "MTXUI_TLS_KEY"
	envTLSSelfSigned    = "MTXUI_TLS_SELF_SIGNED"
	envAuth             = "MTXUI_AUTH"
	envTrustedProxy     = "MTXUI_TRUSTED_PROXY"
	envAuthCallbackFrom = "MTXUI_AUTH_CALLBACK_FROM"
)

// rawSettings holds the flag values as typed, before conversion.
type rawSettings struct {
	listen            string
	callbackListen    string
	hookBaseURL       string
	dataDir           string
	mtxAPI            string
	mtxPlayback       string
	mtxWebRTC         string
	mtxMetrics        string
	mtxCreds          mtx.Credentials
	tlsCert           string
	tlsKey            string
	tlsSelfSigned     bool
	auth              string
	allowRemoteNoAuth bool
	insecurePlainHTTP bool
	trustedProxy      string
	authCallbackFrom  string
	secretKeyFile     string
	secretKeyInline   string
}

// parseSettings reads the command line args, falling back to env for each unset flag.
// It returns the arguments left after the flags, and flag.ErrHelp when help was asked for.
func parseSettings(args []string, env envLookup, out io.Writer) (settings, []string, error) {
	fs := flag.NewFlagSet("mtx-ui", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	raw, err := bindFlags(fs, env)
	if err != nil {
		return settings{}, nil, err
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(out)
			fs.PrintDefaults()
		}
		return settings{}, nil, err
	}
	cfg, err := raw.settings()
	if err != nil {
		return settings{}, nil, err
	}
	return cfg, fs.Args(), nil
}

// bindFlags registers every flag on fs with its environment-derived default.
func bindFlags(fs *flag.FlagSet, env envLookup) (*rawSettings, error) {
	raw := &rawSettings{}
	bindListenFlags(fs, env, raw)
	if err := bindMediaMTXFlags(fs, env, raw); err != nil {
		return nil, err
	}
	if err := bindTLSFlags(fs, env, raw); err != nil {
		return nil, err
	}
	bindAccessFlags(fs, env, raw)
	bindSecretFlags(fs, env, raw)
	return raw, nil
}

func bindListenFlags(fs *flag.FlagSet, env envLookup, raw *rawSettings) {
	fs.StringVar(&raw.listen, "listen", envString(env, envListen, defaultListen), "address to listen on")
	fs.StringVar(&raw.hookBaseURL, "hook-base-url", envString(env, envHookBaseURL, ""),
		"base URL MediaMTX's monitoring hooks post to, for example http://mtx-ui.internal:9180 (default http:// plus --callback-listen)")
	fs.StringVar(&raw.callbackListen, "callback-listen", envString(env, envCallbackListen, defaultCallbackListen),
		"host:port of the plain HTTP listener that serves only the MediaMTX callbacks")
	fs.StringVar(&raw.dataDir, "data", envString(env, envDataDir, defaultDataDir), "data directory")
}

func bindMediaMTXFlags(fs *flag.FlagSet, env envLookup, raw *rawSettings) error {
	fs.StringVar(&raw.mtxAPI, "mtx-api", envString(env, envMTXAPI, defaultMTXAPI), "MediaMTX control API URL")
	fs.StringVar(&raw.mtxPlayback, "mtx-playback", envString(env, envMTXPlayback, defaultMTXPlayback), "MediaMTX playback server URL")
	fs.StringVar(&raw.mtxWebRTC, "mtx-webrtc", envString(env, envMTXWebRTC, defaultMTXWebRTC), "MediaMTX WebRTC server URL")
	fs.StringVar(&raw.mtxMetrics, "mtx-metrics", envString(env, envMTXMetrics, defaultMTXMetrics), "MediaMTX metrics URL")
	// The service password is read only from the environment so it never shows in ps.
	pass, err := envSecret(env, envMTXPass, envMTXPassFile)
	if err != nil {
		return err
	}
	raw.mtxCreds = mtx.Credentials{User: envString(env, envMTXUser, ""), Pass: pass}
	return nil
}

func bindTLSFlags(fs *flag.FlagSet, env envLookup, raw *rawSettings) error {
	selfSigned, err := envBool(env, envTLSSelfSigned)
	if err != nil {
		return err
	}
	fs.StringVar(&raw.tlsCert, "tls-cert", envString(env, envTLSCert, ""), "PEM certificate file")
	fs.StringVar(&raw.tlsKey, "tls-key", envString(env, envTLSKey, ""), "PEM private key file")
	fs.BoolVar(&raw.tlsSelfSigned, "tls-self-signed", selfSigned, "serve HTTPS with a generated self-signed certificate")
	return nil
}

func bindAccessFlags(fs *flag.FlagSet, env envLookup, raw *rawSettings) {
	fs.StringVar(&raw.auth, "auth", envString(env, envAuth, authOn), `sign-in: "on" or "off"`)
	fs.BoolVar(&raw.allowRemoteNoAuth, "allow-remote-without-auth", false, "allow --auth=off on a non-loopback listen address")
	fs.BoolVar(&raw.insecurePlainHTTP, "insecure-plain-http", false, "allow plain HTTP on a non-loopback listen address")
	fs.StringVar(&raw.trustedProxy, "trusted-proxy", envString(env, envTrustedProxy, ""), "comma-separated CIDRs whose X-Forwarded-For is believed")
	fs.StringVar(&raw.authCallbackFrom, "auth-callback-from", envString(env, envAuthCallbackFrom, ""), "comma-separated CIDRs allowed to call the MediaMTX auth callback (empty: loopback only)")
}

// settings converts the raw flag values into typed settings.
func (r *rawSettings) settings() (settings, error) {
	mode, err := parseAuthMode(r.auth)
	if err != nil {
		return settings{}, err
	}
	proxies, err := parsePrefixes(r.trustedProxy)
	if err != nil {
		return settings{}, fmt.Errorf("--trusted-proxy: %w", err)
	}
	callbacks, err := parsePrefixes(r.authCallbackFrom)
	if err != nil {
		return settings{}, fmt.Errorf("--auth-callback-from: %w", err)
	}
	return settings{
		listen:            r.listen,
		callbackListen:    r.callbackListen,
		hookBaseURL:       r.hookBaseURL,
		dataDir:           r.dataDir,
		mtxAPI:            r.mtxAPI,
		mtxPlayback:       r.mtxPlayback,
		mtxWebRTC:         r.mtxWebRTC,
		mtxMetrics:        r.mtxMetrics,
		mtxCreds:          r.mtxCreds,
		tlsCert:           r.tlsCert,
		tlsKey:            r.tlsKey,
		tlsSelfSigned:     r.tlsSelfSigned,
		authMode:          mode,
		allowRemoteNoAuth: r.allowRemoteNoAuth,
		insecurePlainHTTP: r.insecurePlainHTTP,
		trustedProxies:    proxies,
		authCallbackFrom:  callbacks,
		secretKeyFile:     r.secretKeyFile,
		secretKeyInline:   r.secretKeyInline,
	}, nil
}

// parseAuthMode maps the --auth value to the HTTP layer's mode.
func parseAuthMode(value string) (httpapi.AuthMode, error) {
	switch value {
	case authOn:
		return httpapi.AuthRequired, nil
	case authOff:
		return httpapi.AuthDisabled, nil
	default:
		return 0, fmt.Errorf(`--auth must be "on" or "off", got %q`, value)
	}
}

// parsePrefixes reads a comma-separated list of CIDR networks. An empty list gives nil.
func parsePrefixes(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for _, field := range strings.Split(list, ",") {
		text := strings.TrimSpace(field)
		if text == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(text)
		if err != nil {
			return nil, fmt.Errorf("%q is not a CIDR network: %w", text, err)
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}

// envString returns the variable's value, or fallback when it is unset or empty.
func envString(env envLookup, name, fallback string) string {
	if value, ok := env(name); ok && value != "" {
		return value
	}
	return fallback
}

// envBool returns the variable parsed as a boolean, false when unset.
func envBool(env envLookup, name string) (bool, error) {
	value, ok := env(name)
	if !ok || value == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return parsed, nil
}
