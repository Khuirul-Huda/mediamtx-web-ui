// Package httpapi serves the mtx-ui JSON API under /api/v1 and the web UI.
// The route table lives here; handlers live in files grouped by area.
package httpapi

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// Server is the HTTP handler of mtx-ui plus its background event hub.
type Server struct {
	cfg       Config
	limiter   *rateLimiter
	denials   denialThrottle // WP4a: audit throttle for refused MediaMTX requests
	events    *eventHub
	static    *staticAssets
	handler   http.Handler
	callbacks http.Handler
	// activity fans monitoring events out to the Activity streams; its zero value is ready.
	activity activityHub
	// probes lets an enable request wait for the probe hook of its path.
	probes probeBoard
	// keyMu serialises the creation of the hook key; monitorMu serialises monitoring changes with reapply.
	keyMu     sync.Mutex
	monitorMu sync.Mutex
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// New builds the server. It fails when the web assets cannot be prepared.
func New(cfg Config) (*Server, error) {
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	static, err := newStaticAssets(cfg.Assets)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, limiter: newRateLimiter(cfg.Clock), static: static}
	s.events = newEventHub(s.pathsSnapshot)
	callbacks := http.NewServeMux()
	s.handler = s.withSecurityHeaders(s.routes(callbacks))
	s.callbacks = s.withSecurityHeaders(callbacks)
	return s, nil
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

// CallbackHandler serves only the MediaMTX callbacks, for the separate callback listener.
func (s *Server) CallbackHandler() http.Handler { return s.callbacks }

// Run polls MediaMTX for the event stream until ctx ends.
func (s *Server) Run(ctx context.Context) { s.events.run(ctx) }

// mtxCallbackPrefix covers every MediaMTX callback route. The main listener answers it with 404,
// before the generic API catch-all runs.
const mtxCallbackPrefix = "/api/v1/mtx/"

// routes builds the main route table. MediaMTX callbacks (/api/v1/mtx/...) are registered only on
// callbacks, the mux behind CallbackHandler; the main listener answers that prefix with 404.
func (s *Server) routes(callbacks *http.ServeMux) http.Handler {
	mux := http.NewServeMux()
	public := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, s.api(h)) }
	limited := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, s.api(s.rateLimited(h))) }
	mtxCallback := func(pattern string, h http.HandlerFunc) { callbacks.Handle(pattern, s.callbackOnly(h)) }
	mux.Handle(mtxCallbackPrefix, http.NotFoundHandler())
	need := func(role store.Role, pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.api(s.requireRole(role, h)))
	}

	public("GET /api/v1/health", s.handleHealth)
	public("GET /api/v1/auth/state", s.handleAuthState)
	limited("POST /api/v1/auth/login/start", s.handleLoginStart)
	limited("POST /api/v1/auth/login/finish", s.handleLoginFinish)
	public("POST /api/v1/auth/logout", s.handleLogout)
	limited("POST /api/v1/auth/setup/start", s.handleSetupStart)
	limited("POST /api/v1/auth/setup/finish", s.handleRegistrationFinish)
	limited("GET /api/v1/auth/enroll", s.handleEnrollPeek)
	limited("POST /api/v1/auth/enroll/start", s.handleEnrollStart)
	limited("POST /api/v1/auth/enroll/finish", s.handleRegistrationFinish)
	mtxCallback("POST /api/v1/mtx/auth", s.handleMediaMTXAuth)
	mtxCallback("POST /api/v1/mtx/hook/{event}", s.handleMonitorHook)

	viewer, operator, admin := store.RoleViewer, store.RoleOperator, store.RoleAdmin
	need(viewer, "GET /api/v1/me", s.handleMe)
	need(viewer, "POST /api/v1/me/password/start", s.handlePasswordStart)
	need(viewer, "POST /api/v1/me/password/finish", s.handlePasswordFinish)
	need(viewer, "POST /api/v1/me/stream-token", s.handleStreamToken)
	need(viewer, "GET /api/v1/paths", s.handlePaths)
	need(viewer, "GET /api/v1/paths/{name...}", s.handlePath)
	need(viewer, "GET /api/v1/recordings", s.handleRecordings)
	need(viewer, "GET /api/v1/spans/{name...}", s.handleSpans)
	need(viewer, "GET /api/v1/playback", s.handlePlayback)
	need(viewer, "POST /api/v1/live/{rest...}", s.handleWHEP)
	need(viewer, "PATCH /api/v1/live/{rest...}", s.handleWHEP)
	need(viewer, "DELETE /api/v1/live/{rest...}", s.handleWHEP)
	need(viewer, "GET /api/v1/events", s.handleEvents)
	need(viewer, "GET /api/v1/channels", s.handleChannels)

	need(operator, "POST /api/v1/channels", s.handleChannelCreate)
	need(operator, "PATCH /api/v1/channels/{id}", s.handleChannelUpdate)
	need(operator, "DELETE /api/v1/channels/{id}", s.handleChannelDelete)
	need(operator, "GET /api/v1/clients", s.handleClients)
	need(operator, "POST /api/v1/clients/{kind}/{id}/kick", s.handleKick)
	need(operator, "DELETE /api/v1/segments/{name...}", s.handleSegmentDelete)
	need(operator, "PUT /api/v1/channels/{id}/monitoring", s.handleChannelMonitoring)
	need(operator, "GET /api/v1/activity", s.handleActivity)
	need(operator, "GET /api/v1/activity/stream", s.handleActivityStream)

	need(admin, "GET /api/v1/users", s.handleUsers)
	need(admin, "POST /api/v1/users", s.handleUserCreate)
	need(admin, "PATCH /api/v1/users/{id}", s.handleUserUpdate)
	need(admin, "POST /api/v1/users/{id}/reset", s.handleUserReset)
	need(admin, "DELETE /api/v1/users/{id}", s.handleUserDelete)
	need(admin, "GET /api/v1/audit", s.handleAudit)
	need(admin, "GET /api/v1/server/info", s.handleServerInfo)
	need(admin, "GET /api/v1/server/config/global", s.handleGlobalConfig)
	need(admin, "PATCH /api/v1/server/config/global", s.handleGlobalConfigPatch)
	need(admin, "GET /api/v1/server/config/path-defaults", s.handlePathDefaults)
	need(admin, "PATCH /api/v1/server/config/path-defaults", s.handlePathDefaultsPatch)
	need(admin, "GET /api/v1/server/config/paths", s.handlePathConfigs)
	need(admin, "DELETE /api/v1/server/config/global/{key}", s.handleGlobalConfigRestore)
	need(admin, "DELETE /api/v1/server/config/path-defaults/{key}", s.handlePathDefaultsRestore)
	need(admin, "GET /api/v1/server/config/overlay", s.handleOverlay)
	need(admin, "GET /api/v1/server/monitoring", s.handleServerMonitoring)
	need(admin, "PUT /api/v1/server/monitoring", s.handleServerMonitoringPut)
	need(admin, "GET /api/v1/notifications", s.handleNotifications)
	need(admin, "PUT /api/v1/notifications/{card}", s.handleNotificationPut)
	need(admin, "POST /api/v1/notifications/{card}/test", s.handleNotificationTest)

	mux.Handle("/api/", s.api(s.handleNotFound))
	mux.Handle("/", s.static)
	return mux
}
