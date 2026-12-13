package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bytemare/opaque"
	"github.com/bytemare/opaque/message"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// maxFailedLogins is the number of login attempts that locks an account.
const maxFailedLogins = 5

// lockoutDuration is how long an account stays locked after too many attempts.
const lockoutDuration = 15 * time.Minute

// LoginStart is the server's first reply to a login: the flow id and the KE2 message.
type LoginStart struct {
	FlowID string
	KE2    []byte
}

// Principal is the signed-in identity that a request acts as.
type Principal struct {
	UserID int64
	Name   string
	Role   store.Role
}

// Login is a successful sign-in: the principal, the session token and its absolute expiry.
type Login struct {
	Principal Principal
	Token     string
	ExpiresAt time.Time
}

// ClientInfo describes the browser that signs in, for the session record.
type ClientInfo struct {
	IP        string
	UserAgent string
}

// StartLogin answers the client's KE1 for username. Unknown, disabled, record-less
// and locked accounts get a KE2 built from a fake record, so the reply does not reveal them.
func (s *Service) StartLogin(ctx context.Context, username string, ke1 []byte) (LoginStart, error) {
	if !validUsername(username) {
		return LoginStart{}, ErrBadUsername
	}
	request, err := s.server.Deserialize.KE1(ke1)
	if err != nil {
		return LoginStart{}, fmt.Errorf("decoding KE1: %w", err)
	}
	user, err := s.admitLogin(ctx, username)
	if err != nil {
		return LoginStart{}, err
	}
	return s.answerLogin(username, request, user)
}

// admitLogin returns the account to answer with its real record, or nil when the
// answer must come from a fake record. A real attempt is counted, and the attempt
// that reaches the limit locks the account.
func (s *Service) admitLogin(ctx context.Context, username string) (*store.User, error) {
	user, err := s.store.UserByName(ctx, username)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("loading user for login: %w", err)
	}
	now := s.clock.Now()
	if user.Disabled || user.Record == nil || user.LockedUntil.After(now) {
		return nil, nil
	}
	return s.countAttempt(ctx, user, now)
}

// countAttempt records one attempt. An account whose lock has run out starts a
// fresh count. It returns nil when this attempt locks the account.
func (s *Service) countAttempt(ctx context.Context, user store.User, now time.Time) (*store.User, error) {
	if !user.LockedUntil.IsZero() {
		if err := s.store.ResetFailedLogins(ctx, user.ID); err != nil {
			return nil, fmt.Errorf("clearing expired lock: %w", err)
		}
	}
	count, err := s.store.AddFailedLogin(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("recording failed login: %w", err)
	}
	if count < maxFailedLogins {
		return &user, nil
	}
	if err := s.store.LockUser(ctx, user.ID, now.Add(lockoutDuration)); err != nil {
		return nil, fmt.Errorf("locking user: %w", err)
	}
	return nil, nil
}

// answerLogin computes the KE2 and stores the flow that the KE3 will complete.
func (s *Service) answerLogin(username string, ke1 *message.KE1, user *store.User) (LoginStart, error) {
	record, err := s.loginRecord(username, user)
	if err != nil {
		return LoginStart{}, err
	}
	ke2, output, err := s.server.GenerateKE2(ke1, record)
	if err != nil {
		return LoginStart{}, fmt.Errorf("generating KE2: %w", err)
	}
	flow := pendingFlow{kind: flowLogin, username: username, fake: user == nil}
	if user != nil {
		flow.userID = user.ID
		flow.expectedMAC = output.ClientMAC
	}
	id, err := s.flows.open(s.clock.Now(), flow)
	if err != nil {
		return LoginStart{}, err
	}
	return LoginStart{FlowID: id, KE2: ke2.Serialize()}, nil
}

// loginRecord returns the stored record for user, or a fake one when user is nil.
func (s *Service) loginRecord(username string, user *store.User) (*opaque.ClientRecord, error) {
	if user == nil {
		return s.fakeRecord(username)
	}
	registration, err := s.server.Deserialize.RegistrationRecord(user.Record)
	if err != nil {
		return nil, fmt.Errorf("decoding stored record: %w", err)
	}
	return &opaque.ClientRecord{
		CredentialIdentifier: user.CredentialID,
		ClientIdentity:       []byte(user.Name),
		RegistrationRecord:   registration,
	}, nil
}

func (s *Service) fakeRecord(username string) (*opaque.ClientRecord, error) {
	record, err := s.conf.GetFakeRecord(s.fakeCredentialID(username))
	if err != nil {
		return nil, fmt.Errorf("creating fake record: %w", err)
	}
	record.ClientIdentity = []byte(username)
	return record, nil
}

// FinishLogin checks the client's KE3 against the flow and, on success, opens a session.
// The flow is removed whatever the outcome.
func (s *Service) FinishLogin(ctx context.Context, flowID string, ke3 []byte, client ClientInfo) (Login, error) {
	now := s.clock.Now()
	flow, err := s.flows.take(now, flowID)
	if err != nil {
		return Login{}, err
	}
	if flow.kind != flowLogin {
		return Login{}, ErrUnknownFlow
	}
	if err := s.verifyKE3(flow, ke3); err != nil {
		return Login{}, err
	}
	user, err := s.activeUser(ctx, flow.userID, now)
	if err != nil {
		return Login{}, err
	}
	if err := s.store.ResetFailedLogins(ctx, user.ID); err != nil {
		return Login{}, fmt.Errorf("clearing failed logins: %w", err)
	}
	return s.openSession(ctx, user, client, now)
}

// verifyKE3 returns ErrInvalidCredentials unless ke3 proves the password of a real flow.
func (s *Service) verifyKE3(flow pendingFlow, ke3 []byte) error {
	if flow.fake {
		return ErrInvalidCredentials
	}
	message, err := s.server.Deserialize.KE3(ke3)
	if err != nil {
		return ErrInvalidCredentials
	}
	if err := s.server.LoginFinish(message, flow.expectedMAC); err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

// activeUser reloads the account at finish time. A user disabled or locked
// since the start cannot finish the login.
func (s *Service) activeUser(ctx context.Context, userID int64, now time.Time) (store.User, error) {
	user, err := s.store.UserByID(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return store.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return store.User{}, fmt.Errorf("loading user for login: %w", err)
	}
	if user.Disabled || user.LockedUntil.After(now) {
		return store.User{}, ErrInvalidCredentials
	}
	return user, nil
}
