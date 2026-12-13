package httpapi

import (
	"context"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// fakeAuth implements AuthService. Each field scripts one method; a nil field
// returns zero values, except Authenticate and StreamTokenUser, which refuse.
type fakeAuth struct {
	startLogin         func(ctx context.Context, username string, ke1 []byte) (auth.LoginStart, error)
	finishLogin        func(ctx context.Context, flowID string, ke3 []byte, client auth.ClientInfo) (auth.Login, error)
	authenticate       func(ctx context.Context, token string) (auth.Principal, store.Session, error)
	logout             func(ctx context.Context, token string) error
	setupRequired      func(ctx context.Context) (bool, error)
	startSetup         func(ctx context.Context, setupToken, username string, request []byte) (auth.RegistrationStart, error)
	startEnrollment    func(ctx context.Context, enrollToken string, request []byte) (auth.RegistrationStart, string, error)
	peekEnrollment     func(ctx context.Context, enrollToken string) (string, error)
	startPassword      func(ctx context.Context, p auth.Principal, request []byte) (auth.RegistrationStart, error)
	finishRegistration func(ctx context.Context, flowID string, record []byte) (auth.Principal, error)
	createUser         func(ctx context.Context, name string, role store.Role) (store.User, string, error)
	resetUser          func(ctx context.Context, userID int64) (string, error)
	removeUser         func(ctx context.Context, userID int64) error
	changeRole         func(ctx context.Context, userID int64, role store.Role) error
	disable            func(ctx context.Context, userID int64) error
	rotateStreamToken  func(ctx context.Context, userID int64) (string, error)
	streamTokenUser    func(ctx context.Context, token string) (store.User, error)
}

// StartLogin answers a login's first message through the scripted function.
func (f *fakeAuth) StartLogin(ctx context.Context, username string, ke1 []byte) (auth.LoginStart, error) {
	if f.startLogin == nil {
		return auth.LoginStart{}, nil
	}
	return f.startLogin(ctx, username, ke1)
}

// FinishLogin completes a login through the scripted function.
func (f *fakeAuth) FinishLogin(ctx context.Context, flowID string, ke3 []byte, client auth.ClientInfo) (auth.Login, error) {
	if f.finishLogin == nil {
		return auth.Login{}, nil
	}
	return f.finishLogin(ctx, flowID, ke3, client)
}

// Authenticate resolves a session token; by default every token is refused.
func (f *fakeAuth) Authenticate(ctx context.Context, token string) (auth.Principal, store.Session, error) {
	if f.authenticate == nil {
		return auth.Principal{}, store.Session{}, auth.ErrSessionInvalid
	}
	return f.authenticate(ctx, token)
}

// Logout ends a session.
func (f *fakeAuth) Logout(ctx context.Context, token string) error {
	if f.logout == nil {
		return nil
	}
	return f.logout(ctx, token)
}

// SetupRequired reports whether the first administrator is missing.
func (f *fakeAuth) SetupRequired(ctx context.Context) (bool, error) {
	if f.setupRequired == nil {
		return false, nil
	}
	return f.setupRequired(ctx)
}

// StartSetup begins creating the first administrator.
func (f *fakeAuth) StartSetup(ctx context.Context, setupToken, username string, request []byte) (auth.RegistrationStart, error) {
	if f.startSetup == nil {
		return auth.RegistrationStart{}, nil
	}
	return f.startSetup(ctx, setupToken, username, request)
}

// StartEnrollment begins an enrollment from a one-time token.
func (f *fakeAuth) StartEnrollment(ctx context.Context, enrollToken string, request []byte) (auth.RegistrationStart, string, error) {
	if f.startEnrollment == nil {
		return auth.RegistrationStart{}, "", nil
	}
	return f.startEnrollment(ctx, enrollToken, request)
}

// PeekEnrollment returns the username an enrollment token belongs to.
func (f *fakeAuth) PeekEnrollment(ctx context.Context, enrollToken string) (string, error) {
	if f.peekEnrollment == nil {
		return "", nil
	}
	return f.peekEnrollment(ctx, enrollToken)
}

// StartPasswordChange begins a password change for the principal.
func (f *fakeAuth) StartPasswordChange(ctx context.Context, p auth.Principal, request []byte) (auth.RegistrationStart, error) {
	if f.startPassword == nil {
		return auth.RegistrationStart{}, nil
	}
	return f.startPassword(ctx, p, request)
}

// FinishRegistration completes a setup, enrollment or password change.
func (f *fakeAuth) FinishRegistration(ctx context.Context, flowID string, record []byte) (auth.Principal, error) {
	if f.finishRegistration == nil {
		return auth.Principal{}, nil
	}
	return f.finishRegistration(ctx, flowID, record)
}

// CreateUser adds a user and returns its enrollment token.
func (f *fakeAuth) CreateUser(ctx context.Context, name string, role store.Role) (store.User, string, error) {
	if f.createUser == nil {
		return store.User{}, "", nil
	}
	return f.createUser(ctx, name, role)
}

// ResetUser returns a new enrollment token for the user.
func (f *fakeAuth) ResetUser(ctx context.Context, userID int64) (string, error) {
	if f.resetUser == nil {
		return "", nil
	}
	return f.resetUser(ctx, userID)
}

// RemoveUser deletes the user.
func (f *fakeAuth) RemoveUser(ctx context.Context, userID int64) error {
	if f.removeUser == nil {
		return nil
	}
	return f.removeUser(ctx, userID)
}

// ChangeRole sets the user's role.
func (f *fakeAuth) ChangeRole(ctx context.Context, userID int64, role store.Role) error {
	if f.changeRole == nil {
		return nil
	}
	return f.changeRole(ctx, userID, role)
}

// Disable disables the user.
func (f *fakeAuth) Disable(ctx context.Context, userID int64) error {
	if f.disable == nil {
		return nil
	}
	return f.disable(ctx, userID)
}

// RotateStreamToken returns a new stream token for the user.
func (f *fakeAuth) RotateStreamToken(ctx context.Context, userID int64) (string, error) {
	if f.rotateStreamToken == nil {
		return "", nil
	}
	return f.rotateStreamToken(ctx, userID)
}

// StreamTokenUser resolves a stream token; by default every token is refused.
func (f *fakeAuth) StreamTokenUser(ctx context.Context, token string) (store.User, error) {
	if f.streamTokenUser == nil {
		return store.User{}, auth.ErrBadToken
	}
	return f.streamTokenUser(ctx, token)
}
