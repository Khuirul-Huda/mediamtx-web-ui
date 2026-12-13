// Package auth runs the server side of OPAQUE (RFC 9807) sign-in, the browser
// session lifecycle, one-time enrollment and setup tokens, account lockout and
// stream tokens for mtx-ui. It never stores a password, a session token or a
// setup token; only SHA-256 hashes of bearer tokens reach the database.
package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/bytemare/opaque"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueconf"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// Clock supplies the current time. Tests inject a fake clock.
type Clock interface {
	Now() time.Time
}

// systemClock reads the wall clock.
type systemClock struct{}

// Now returns the current time.
func (systemClock) Now() time.Time { return time.Now() }

// Store is the part of the store package that the service uses.
type Store interface {
	SecretSetting(ctx context.Context, key string) ([]byte, error)
	PutSecretSetting(ctx context.Context, key string, value []byte) error
	CreateUser(ctx context.Context, u store.NewUser) (store.User, error)
	UserByID(ctx context.Context, id int64) (store.User, error)
	UserByName(ctx context.Context, name string) (store.User, error)
	CountActiveAdmins(ctx context.Context) (int, error)
	SetUserRole(ctx context.Context, id int64, role store.Role) error
	DisableUser(ctx context.Context, id int64) error
	SetUserRecord(ctx context.Context, id int64, record []byte) error
	DeleteUser(ctx context.Context, id int64) error
	AddFailedLogin(ctx context.Context, id int64) (int, error)
	ResetFailedLogins(ctx context.Context, id int64) error
	LockUser(ctx context.Context, id int64, until time.Time) error
	CreateSession(ctx context.Context, sess store.Session) error
	SessionByHash(ctx context.Context, hash []byte) (store.Session, error)
	TouchSession(ctx context.Context, hash []byte, at time.Time) error
	DeleteSession(ctx context.Context, hash []byte) error
	DeleteUserSessions(ctx context.Context, userID int64) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error)
	PutEnrollment(ctx context.Context, e store.Enrollment) error
	ConsumeEnrollment(ctx context.Context, hash []byte, now time.Time) (store.Enrollment, error)
	PeekEnrollment(ctx context.Context, hash []byte, now time.Time) (store.Enrollment, error)
	ReplaceStreamToken(ctx context.Context, userID int64, hash []byte) error
	StreamTokenUser(ctx context.Context, hash []byte) (store.User, error)
}

var _ Store = (*store.Store)(nil)

// Config holds the dependencies of a Service. A nil Clock means the system clock.
type Config struct {
	Store Store
	Clock Clock
}

// Service answers every authentication and account request for mtx-ui.
type Service struct {
	store  Store
	clock  Clock
	conf   *opaque.Configuration
	server *opaque.Server
	flows  *flowTable

	setupMu   sync.Mutex
	setupHash []byte // SHA-256 of the current setup token; nil when none is valid

	adminMu sync.Mutex // serializes changes that could remove the last admin
}

// New returns a Service. It loads the OPAQUE server key material from the store,
// or creates and stores it the first time.
func New(ctx context.Context, cfg Config) (*Service, error) {
	if cfg.Store == nil {
		return nil, errors.New("auth: a store is required")
	}
	clock := cfg.Clock
	if clock == nil {
		clock = systemClock{}
	}
	conf := opaqueconf.Configuration()
	server, err := conf.Server()
	if err != nil {
		return nil, fmt.Errorf("creating opaque server: %w", err)
	}
	svc := &Service{
		store:  cfg.Store,
		clock:  clock,
		conf:   conf,
		server: server,
		flows:  newFlowTable(),
	}
	if err := svc.loadOrCreateKeys(ctx); err != nil {
		return nil, err
	}
	return svc, nil
}

// principalOf returns the identity that a user row describes.
func principalOf(user store.User) Principal {
	return Principal{UserID: user.ID, Name: user.Name, Role: user.Role}
}
