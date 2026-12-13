package httpapi

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/netip"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/monitor"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
	alerts "github.com/Khuirul-Huda/mediamtx-web-ui/internal/notify"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// AuthService is the part of auth.Service the HTTP layer uses.
type AuthService interface {
	StartLogin(ctx context.Context, username string, ke1 []byte) (auth.LoginStart, error)
	FinishLogin(ctx context.Context, flowID string, ke3 []byte, client auth.ClientInfo) (auth.Login, error)
	Authenticate(ctx context.Context, token string) (auth.Principal, store.Session, error)
	Logout(ctx context.Context, token string) error
	SetupRequired(ctx context.Context) (bool, error)
	StartSetup(ctx context.Context, setupToken, username string, request []byte) (auth.RegistrationStart, error)
	StartEnrollment(ctx context.Context, enrollToken string, request []byte) (auth.RegistrationStart, string, error)
	PeekEnrollment(ctx context.Context, enrollToken string) (string, error)
	StartPasswordChange(ctx context.Context, p auth.Principal, request []byte) (auth.RegistrationStart, error)
	FinishRegistration(ctx context.Context, flowID string, record []byte) (auth.Principal, error)
	CreateUser(ctx context.Context, name string, role store.Role) (store.User, string, error)
	ResetUser(ctx context.Context, userID int64) (string, error)
	RemoveUser(ctx context.Context, userID int64) error
	ChangeRole(ctx context.Context, userID int64, role store.Role) error
	Disable(ctx context.Context, userID int64) error
	RotateStreamToken(ctx context.Context, userID int64) (string, error)
	StreamTokenUser(ctx context.Context, token string) (store.User, error)
}

// Store is the part of store.Store the HTTP layer reads and writes directly.
type Store interface {
	ListUsers(ctx context.Context) ([]store.User, error)
	UserByID(ctx context.Context, id int64) (store.User, error)
	EnableUser(ctx context.Context, id int64) error
	AppendAudit(ctx context.Context, e store.AuditEntry) (int64, error)
	ListAudit(ctx context.Context, q store.AuditQuery) ([]store.AuditEntry, error)
	CreateChannel(ctx context.Context, c store.Channel) (store.Channel, error)
	ChannelByID(ctx context.Context, id int64) (store.Channel, error)
	ListChannels(ctx context.Context) ([]store.Channel, error)
	UpdateChannel(ctx context.Context, c store.Channel) (store.Channel, error)
	DeleteChannel(ctx context.Context, id int64) error
	PutOverlay(ctx context.Context, e store.OverlayEntry) error
	OverlayEntry(ctx context.Context, scope, name, key string) (store.OverlayEntry, error)
	OverlayEntries(ctx context.Context, scope, name string) ([]store.OverlayEntry, error)
	DeleteOverlayEntry(ctx context.Context, scope, name, key string) error
	DeleteOverlayPath(ctx context.Context, name string) error
	ChannelByPath(ctx context.Context, path string) (store.Channel, error)
	SetChannelMonitored(ctx context.Context, id int64, monitored bool) error
	AppendMonitorEvent(ctx context.Context, e store.MonitorEvent) (int64, error)
	ListMonitorEvents(ctx context.Context, q store.MonitorQuery) ([]store.MonitorEvent, error)
	SecretSetting(ctx context.Context, key string) ([]byte, error)
	PutSecretSetting(ctx context.Context, key string, value []byte) error
	Setting(ctx context.Context, key string) ([]byte, error)
	PutSetting(ctx context.Context, key string, value []byte) error
}

// MediaMTX is the part of mtx.Client the HTTP layer uses.
type MediaMTX interface {
	Info(ctx context.Context) (mtx.Info, error)
	Paths(ctx context.Context) ([]mtx.Path, error)
	Path(ctx context.Context, name string) (mtx.Path, error)
	Recordings(ctx context.Context) ([]mtx.Recording, error)
	DeleteSegment(ctx context.Context, path string, start time.Time) error
	Clients(ctx context.Context) ([]mtx.Conn, error)
	Kick(ctx context.Context, kind mtx.ConnKind, id string) error
	GlobalConfig(ctx context.Context) (json.RawMessage, error)
	PatchGlobalConfig(ctx context.Context, patch json.RawMessage) error
	PathDefaults(ctx context.Context) (json.RawMessage, error)
	PatchPathDefaults(ctx context.Context, patch json.RawMessage) error
	PathConfigs(ctx context.Context) ([]json.RawMessage, error)
	PathConfig(ctx context.Context, name string) (json.RawMessage, error)
	AddPathConfig(ctx context.Context, name string, conf json.RawMessage) error
	PatchPathConfig(ctx context.Context, name string, patch json.RawMessage) error
	DeletePathConfig(ctx context.Context, name string) error
	PlaybackList(ctx context.Context, r mtx.Range) ([]mtx.Segment, error)
	OpenPlayback(ctx context.Context, req mtx.PlaybackRequest, header http.Header) (*http.Response, error)
	WHEP(ctx context.Context, req mtx.WHEPRequest) (*http.Response, error)
	Metrics(ctx context.Context) ([]byte, error)
}

// Clock returns the current time; tests pass a fake.
type Clock interface{ Now() time.Time }

// AuthMode says whether sign-in is required.
type AuthMode int

const (
	// AuthRequired makes every non-public route need a session.
	AuthRequired AuthMode = iota
	// AuthDisabled treats every request as a local admin.
	AuthDisabled
)

// Config wires the HTTP layer to its dependencies.
type Config struct {
	Auth    AuthService
	Store   Store
	MTX     MediaMTX
	Assets  fs.FS // the web UI; index.html at its root
	Clock   Clock // nil -> real clock
	Version string
	Mode    AuthMode
	// TLS is true when the listener serves HTTPS (enables HSTS).
	TLS bool
	// ServiceCredentials is the user/password mtx-ui uses towards MediaMTX;
	// /mtx/auth allows every action for it.
	ServiceCredentials mtx.Credentials
	// AuthCallbackFrom lists the source networks allowed to call /mtx/auth.
	AuthCallbackFrom []netip.Prefix
	// TrustedProxies lists proxies whose X-Forwarded-For is believed.
	TrustedProxies []netip.Prefix
	// HookBaseURL is the base URL MediaMTX's monitoring hooks post to, for example http://127.0.0.1:9180.
	HookBaseURL string
	// EventSinks receive every monitoring event after it is stored, in addition to the Activity page.
	EventSinks []monitor.EventSink
	// Notifier sends the notification cards and serves the Notifications page. Nil answers 503 on those routes.
	Notifier *alerts.Notifier
}
