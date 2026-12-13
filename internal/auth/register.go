package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// RegistrationStart is the server's first reply to a registration: the flow id and the response.
type RegistrationStart struct {
	FlowID   string
	Response []byte
}

// SetupRequired reports whether no active administrator exists yet.
func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	admins, err := s.store.CountActiveAdmins(ctx)
	if err != nil {
		return false, fmt.Errorf("counting admins: %w", err)
	}
	return admins == 0, nil
}

// NewSetupToken issues the token that lets the first administrator register. It
// replaces any earlier setup token and returns ErrBadToken once setup is done.
func (s *Service) NewSetupToken(ctx context.Context) (string, error) {
	required, err := s.SetupRequired(ctx)
	if err != nil {
		return "", err
	}
	if !required {
		return "", ErrBadToken
	}
	token, err := newToken()
	if err != nil {
		return "", err
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	s.setupHash = hashToken(token)
	return token, nil
}

// StartSetup begins the first administrator's registration. It needs the setup token and a setup still required.
func (s *Service) StartSetup(ctx context.Context, setupToken, username string, request []byte) (RegistrationStart, error) {
	if !s.matchesSetupToken(setupToken) {
		return RegistrationStart{}, ErrBadToken
	}
	required, err := s.SetupRequired(ctx)
	if err != nil {
		return RegistrationStart{}, err
	}
	if !required {
		return RegistrationStart{}, ErrBadToken
	}
	if !validUsername(username) {
		return RegistrationStart{}, ErrBadUsername
	}
	credentialID, err := randomBytes(credentialIDBytes)
	if err != nil {
		return RegistrationStart{}, err
	}
	return s.beginRegistration(pendingFlow{kind: flowSetup, username: username, credentialID: credentialID}, request)
}

// matchesSetupToken compares the SHA-256 of token with the stored setup hash in constant time.
func (s *Service) matchesSetupToken(token string) bool {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	if s.setupHash == nil {
		return false
	}
	return subtle.ConstantTimeCompare(hashToken(token), s.setupHash) == 1
}

// clearSetupToken invalidates the setup token once the first administrator exists.
func (s *Service) clearSetupToken() {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	s.setupHash = nil
}

// StartEnrollment begins registration with an enrollment token. It returns the user's name, which the client needs to finish.
func (s *Service) StartEnrollment(ctx context.Context, enrollToken string, request []byte) (RegistrationStart, string, error) {
	user, err := s.enrollmentUser(ctx, enrollToken)
	if err != nil {
		return RegistrationStart{}, "", err
	}
	start, err := s.beginRegistration(pendingFlow{
		kind:         flowEnrollment,
		userID:       user.ID,
		username:     user.Name,
		credentialID: user.CredentialID,
		tokenHash:    hashToken(enrollToken),
	}, request)
	if err != nil {
		return RegistrationStart{}, "", err
	}
	return start, user.Name, nil
}

// PeekEnrollment returns the username that an enrollment token belongs to, for the enrollment page.
func (s *Service) PeekEnrollment(ctx context.Context, enrollToken string) (string, error) {
	user, err := s.enrollmentUser(ctx, enrollToken)
	if err != nil {
		return "", err
	}
	return user.Name, nil
}

// enrollmentUser returns the enabled user that a live enrollment token belongs to.
func (s *Service) enrollmentUser(ctx context.Context, enrollToken string) (store.User, error) {
	enrollment, err := s.store.PeekEnrollment(ctx, hashToken(enrollToken), s.clock.Now())
	if errors.Is(err, store.ErrNotFound) {
		return store.User{}, ErrBadToken
	}
	if err != nil {
		return store.User{}, fmt.Errorf("reading enrollment: %w", err)
	}
	user, err := s.store.UserByID(ctx, enrollment.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return store.User{}, ErrBadToken
	}
	if err != nil {
		return store.User{}, fmt.Errorf("loading enrollment user: %w", err)
	}
	if user.Disabled {
		return store.User{}, ErrBadToken
	}
	return user, nil
}

// StartPasswordChange begins a new registration for the signed-in principal.
func (s *Service) StartPasswordChange(ctx context.Context, p Principal, request []byte) (RegistrationStart, error) {
	user, err := s.store.UserByID(ctx, p.UserID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && user.Disabled) {
		return RegistrationStart{}, ErrSessionInvalid
	}
	if err != nil {
		return RegistrationStart{}, fmt.Errorf("loading user: %w", err)
	}
	return s.beginRegistration(pendingFlow{
		kind:         flowPasswordChange,
		userID:       user.ID,
		username:     user.Name,
		credentialID: user.CredentialID,
	}, request)
}

// beginRegistration answers the client's registration request and stores the flow.
func (s *Service) beginRegistration(f pendingFlow, request []byte) (RegistrationStart, error) {
	req, err := s.server.Deserialize.RegistrationRequest(request)
	if err != nil {
		return RegistrationStart{}, fmt.Errorf("decoding registration request: %w", err)
	}
	response, err := s.server.RegistrationResponse(req, f.credentialID, nil)
	if err != nil {
		return RegistrationStart{}, fmt.Errorf("creating registration response: %w", err)
	}
	id, err := s.flows.open(s.clock.Now(), f)
	if err != nil {
		return RegistrationStart{}, err
	}
	return RegistrationStart{FlowID: id, Response: response.Serialize()}, nil
}

// FinishRegistration stores the client's registration record for the flow and returns the resulting principal.
// Setup creates the admin, enrollment consumes its token, and a password change ends every session of the user.
func (s *Service) FinishRegistration(ctx context.Context, flowID string, record []byte) (Principal, error) {
	flow, err := s.flows.take(s.clock.Now(), flowID)
	if err != nil {
		return Principal{}, err
	}
	if _, err := s.server.Deserialize.RegistrationRecord(record); err != nil {
		return Principal{}, fmt.Errorf("%w: decoding registration record: %v", ErrBadRecord, err)
	}
	switch flow.kind {
	case flowSetup:
		return s.finishSetup(ctx, flow, record)
	case flowEnrollment:
		return s.finishEnrollment(ctx, flow, record)
	case flowPasswordChange:
		return s.finishPasswordChange(ctx, flow, record)
	default:
		return Principal{}, ErrUnknownFlow
	}
}

// finishSetup creates the first administrator, unless another one was created meanwhile.
func (s *Service) finishSetup(ctx context.Context, flow pendingFlow, record []byte) (Principal, error) {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	required, err := s.SetupRequired(ctx)
	if err != nil {
		return Principal{}, err
	}
	if !required {
		return Principal{}, ErrBadToken
	}
	user, err := s.store.CreateUser(ctx, store.NewUser{
		Name:         flow.username,
		Role:         store.RoleAdmin,
		CredentialID: flow.credentialID,
	})
	if err != nil {
		return Principal{}, fmt.Errorf("creating admin: %w", err)
	}
	if err := s.store.SetUserRecord(ctx, user.ID, record); err != nil {
		return Principal{}, s.discardUser(ctx, user.ID, fmt.Errorf("storing admin record: %w", err))
	}
	s.clearSetupToken()
	return principalOf(user), nil
}

// discardUser removes a user whose registration could not be completed, so its
// name is free for a retry. The cause is returned with any removal failure joined to it.
func (s *Service) discardUser(ctx context.Context, userID int64, cause error) error {
	if err := s.store.DeleteUser(ctx, userID); err != nil {
		return errors.Join(cause, fmt.Errorf("removing unfinished user: %w", err))
	}
	return cause
}

// finishEnrollment consumes the enrollment token and stores the record.
func (s *Service) finishEnrollment(ctx context.Context, flow pendingFlow, record []byte) (Principal, error) {
	enrollment, err := s.store.ConsumeEnrollment(ctx, flow.tokenHash, s.clock.Now())
	if errors.Is(err, store.ErrNotFound) {
		return Principal{}, ErrBadToken
	}
	if err != nil {
		return Principal{}, fmt.Errorf("consuming enrollment: %w", err)
	}
	if err := s.store.SetUserRecord(ctx, enrollment.UserID, record); err != nil {
		return Principal{}, fmt.Errorf("storing user record: %w", err)
	}
	return s.principalByID(ctx, enrollment.UserID)
}

// finishPasswordChange stores the new record and ends every session of the user.
// The API has no session argument, so the caller's own session also ends.
func (s *Service) finishPasswordChange(ctx context.Context, flow pendingFlow, record []byte) (Principal, error) {
	if err := s.store.SetUserRecord(ctx, flow.userID, record); err != nil {
		return Principal{}, fmt.Errorf("storing user record: %w", err)
	}
	if err := s.store.DeleteUserSessions(ctx, flow.userID); err != nil {
		return Principal{}, fmt.Errorf("ending user sessions: %w", err)
	}
	return s.principalByID(ctx, flow.userID)
}

func (s *Service) principalByID(ctx context.Context, userID int64) (Principal, error) {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return Principal{}, fmt.Errorf("loading user: %w", err)
	}
	return principalOf(user), nil
}
